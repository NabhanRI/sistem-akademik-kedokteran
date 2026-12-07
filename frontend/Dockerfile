# Tahap 1: build file statis
FROM node:22-alpine AS build
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

# Tahap 2: sajikan hasil build dengan nginx
FROM nginx:1.27-alpine
# Template ini diproses saat start: ${APP_PORT} diganti nilai dari environment
COPY nginx.conf.template /etc/nginx/templates/default.conf.template
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 80
