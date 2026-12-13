FROM nginx:alpine

# Copy all files to nginx html directory
COPY . /usr/share/nginx/html/

# The image substitutes environment variables into this template at startup
COPY default.conf.template /etc/nginx/templates/default.conf.template
ENV API_URL=http://localhost:8082/api/v1

# Expose port 80
EXPOSE 80

# Start nginx
CMD ["nginx", "-g", "daemon off;"]
