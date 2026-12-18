# Builds the web app and serves it with nginx, which also forwards /api to the
# API container. Build from the repository root:
#   docker build -f frontend/Dockerfile -t eq-web .
FROM node:22-alpine AS build
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
ENV VITE_API_BASE_URL=/api/v1
RUN npm run build

FROM nginx:1.27-alpine
COPY deploy/nginx.conf /etc/nginx/conf.d/default.conf
COPY deploy/security-headers.inc /etc/nginx/conf.d/security-headers.inc
COPY --from=build /src/frontend/dist /usr/share/nginx/html
EXPOSE 80
