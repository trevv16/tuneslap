#!/bin/sh
# Creates the TuneSlap buckets on an S3-compatible server and sets their access.
#
#   scripts/init-buckets.sh [endpoint-url]
#
# Reads AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY, MEDIA_BUCKET,
# USER_UPLOADS_BUCKET and APP_ORIGINS (comma separated). Needs the aws CLI.
# Leave the endpoint out for AWS S3.
#
# The media bucket gets anonymous read of single objects. Nothing gets anonymous
# write, delete or list. The uploads bucket stays private.
set -eu

ENDPOINT="${1:-}"
: "${MEDIA_BUCKET:?set MEDIA_BUCKET}"
: "${USER_UPLOADS_BUCKET:?set USER_UPLOADS_BUCKET}"
: "${APP_ORIGINS:?set APP_ORIGINS}"

s3api() {
  if [ -n "$ENDPOINT" ]; then
    aws --endpoint-url "$ENDPOINT" s3api "$@"
  else
    aws s3api "$@"
  fi
}

tries=0
until s3api list-buckets >/dev/null 2>&1; do
  tries=$((tries + 1))
  if [ "$tries" -ge 60 ]; then
    echo "storage did not answer, or the keys were rejected" >&2
    exit 1
  fi
  sleep 2
done

origins=$(printf '%s' "$APP_ORIGINS" | tr -d ' ' | sed 's/,/","/g')
cors="{\"CORSRules\":[{\"AllowedOrigins\":[\"$origins\"],\"AllowedMethods\":[\"GET\",\"HEAD\",\"PUT\"],\"AllowedHeaders\":[\"*\"],\"ExposeHeaders\":[\"ETag\"],\"MaxAgeSeconds\":3600}]}"

for bucket in "$MEDIA_BUCKET" "$USER_UPLOADS_BUCKET"; do
  s3api head-bucket --bucket "$bucket" >/dev/null 2>&1 || s3api create-bucket --bucket "$bucket" >/dev/null
  s3api put-bucket-cors --bucket "$bucket" --cors-configuration "$cors"
done

s3api put-bucket-policy --bucket "$MEDIA_BUCKET" --policy \
  "{\"Version\":\"2012-10-17\",\"Statement\":[{\"Effect\":\"Allow\",\"Principal\":\"*\",\"Action\":\"s3:GetObject\",\"Resource\":\"arn:aws:s3:::$MEDIA_BUCKET/*\"}]}"

echo "buckets ready: $MEDIA_BUCKET (public read), $USER_UPLOADS_BUCKET (private)"
