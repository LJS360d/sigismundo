# syntax=docker/dockerfile:1
FROM node:26.15.1-alpine AS build
WORKDIR /app
COPY package.json pnpm-lock.yaml ./
# Pinned by package.json packageManager (Node 25+ ships no corepack).
# hadolint ignore=DL3016
RUN npm install -g "$(node -p 'require("./package.json").packageManager')"
RUN --mount=type=cache,target=/pnpm/store pnpm install --frozen-lockfile --store-dir /pnpm/store
COPY . .
RUN pnpm run build

FROM nginx:1.31.11-alpine
ENV API_URL=http://sigismundo:8080
COPY nginx.conf.template /etc/nginx/templates/default.conf.template
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 80
