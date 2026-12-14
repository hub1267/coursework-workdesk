FROM node:24-alpine AS build
WORKDIR /app
COPY frontend/package*.json ./
RUN npm ci --no-fund --no-audit
COPY frontend/ ./
RUN npm run build
FROM nginxinc/nginx-unprivileged:stable-alpine
COPY --from=build /app/dist /usr/share/nginx/html
COPY --from=build /app/node_modules/swagger-ui-dist/swagger-ui-bundle.js /usr/share/nginx/html/swagger/
COPY --from=build /app/node_modules/swagger-ui-dist/swagger-ui.css /usr/share/nginx/html/swagger/
COPY docs/api/openapi.yaml /usr/share/nginx/html/swagger/
COPY frontend/nginx.conf /etc/nginx/conf.d/default.conf
