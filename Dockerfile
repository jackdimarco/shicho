FROM golang:1.24.3-alpine AS go-builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal

RUN mkdir -p /out \
  && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/shicho-server ./cmd/server \
  && GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o /out/shicho.wasm ./cmd/wasm \
  && GOROOT="$(go env GOROOT)" \
  && if [ -f "$GOROOT/lib/wasm/wasm_exec.js" ]; then \
       cp "$GOROOT/lib/wasm/wasm_exec.js" /out/wasm_exec.js; \
     else \
       cp "$GOROOT/misc/wasm/wasm_exec.js" /out/wasm_exec.js; \
     fi

FROM node:24-alpine AS web-builder

WORKDIR /src/web

COPY web/package.json web/package-lock.json ./
RUN npm ci

COPY web ./
COPY --from=go-builder /out/shicho.wasm /out/wasm_exec.js ./public/

RUN npm run build \
  && node -e 'const fs=require("fs"),path=require("path"),zlib=require("zlib");const exts=new Set([".wasm",".js",".css",".svg"]);const walk=(d)=>{for(const e of fs.readdirSync(d,{withFileTypes:true})){const p=path.join(d,e.name);if(e.isDirectory())walk(p);else if(exts.has(path.extname(e.name)))fs.writeFileSync(p+".gz",zlib.gzipSync(fs.readFileSync(p),{level:9}));}};walk("dist");'

FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /srv

COPY --from=go-builder /out/shicho-server /usr/local/bin/shicho-server
COPY --from=web-builder /src/web/dist /srv/web

ENV SHICHO_STATIC_DIR=/srv/web
ENV PORT=8080

EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/shicho-server"]
