FROM golang:1.23-bookworm AS builder

WORKDIR /build
COPY server.go .
RUN CGO_ENABLED=0 go build -o server server.go

FROM debian:bookworm-slim

# Install pandoc and LaTeX dependencies for PDF generation
RUN apt-get update && apt-get install -y --no-install-recommends \
    pandoc \
    texlive-latex-base \
    texlive-latex-extra \
    texlive-latex-recommended \
    texlive-fonts-recommended \
    texlive-xetex \
    lmodern \
    && rm -rf /var/lib/apt/lists/*

COPY --from=builder /build/server /usr/local/bin/server

EXPOSE 80

CMD ["server"]
