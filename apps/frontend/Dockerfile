FROM node:24-alpine AS deps
WORKDIR /app
COPY package.json package-lock.json ./
COPY apps/frontend/package.json ./apps/frontend/package.json
RUN npm ci

FROM deps AS dev
COPY apps/frontend ./apps/frontend
EXPOSE 3000
CMD ["npm", "run", "dev:frontend"]

FROM dev AS build
ENV NEXT_TELEMETRY_DISABLED=1
RUN npm run build:frontend

FROM node:24-alpine AS runtime
WORKDIR /app
ENV NODE_ENV=production NEXT_TELEMETRY_DISABLED=1 HOSTNAME=0.0.0.0 PORT=3000
RUN addgroup -g 1001 app && adduser -D -u 1001 -G app app
COPY --from=build --chown=app:app /app/apps/frontend/.next/standalone ./
COPY --from=build --chown=app:app /app/apps/frontend/.next/static ./apps/frontend/.next/static
COPY --from=build --chown=app:app /app/apps/frontend/public ./apps/frontend/public
USER app
EXPOSE 3000
HEALTHCHECK --interval=15s --timeout=3s --start-period=20s CMD wget -q -O /dev/null http://127.0.0.1:3000/ || exit 1
CMD ["node", "apps/frontend/server.js"]
