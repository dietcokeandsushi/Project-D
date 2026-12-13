# Build stage: compile the Flutter web app.
FROM ghcr.io/cirruslabs/flutter:stable AS build

WORKDIR /app

COPY pubspec.yaml pubspec.lock ./
RUN flutter pub get

COPY . .
# The web app needs the API address at build time.
ARG API_BASE_URL=http://localhost:8080/api/v1
RUN flutter build web --release --dart-define=API_BASE_URL=${API_BASE_URL}

# Run stage: a small nginx server for the static files.
FROM nginx:1.27-alpine

COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/build/web /usr/share/nginx/html

EXPOSE 80
