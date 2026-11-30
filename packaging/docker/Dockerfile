# Huawei Cloud Backup console as a container image. It is built from the signed
# server package of a release (the same files as the appliance and the
# Linux packages), including the agent installers the console offers:
#
#   docker build --build-arg VERSION=0.46.2 -t hcb:0.46.2 .
#
# with hcb-server_<VERSION>_amd64.deb in this folder. The image holds
# only the console (a static program), CA certificates and time zones — no
# shell or system tools — and runs as the unprivileged user 10001 (the
# same user as the first images, so existing data volumes stay writable).
FROM debian:trixie-slim@sha256:a72b4433de1cf7d6bae0c4cee74d0547f58601a643b3375f070c51600d63b6b2 AS package
ARG VERSION
COPY hcb-server_${VERSION}_amd64.deb /tmp/server.deb
RUN dpkg-deb -x /tmp/server.deb /pkg \
 && install -d -m 0700 -o 10001 -g 10001 /pkg/var/lib/hcb

# Debian 13 (trixie) base, pinned by digest; 0.55 moved from Debian 12.
FROM gcr.io/distroless/static-debian13:nonroot@sha256:aafe993665bf6200db38a02c11a9351e782a84b6a45e7f33b6695638c88e3931
ARG VERSION
LABEL org.opencontainers.image.title="Huawei Cloud Backup" \
      org.opencontainers.image.description="Huawei Cloud Backup console: self-hosted backup for Windows, Linux, Proxmox, VMware, Hyper-V, databases, NAS and Microsoft 365" \
      org.opencontainers.image.source="https://github.com/tomitobio/huawei-cloud-backup" \
      org.opencontainers.image.url="https://hcb.com/" \
      org.opencontainers.image.vendor="MaxZit" \
      org.opencontainers.image.licenses="AGPL-3.0-only" \
      org.opencontainers.image.version="${VERSION}"
COPY --from=package /pkg/usr/bin/hcb-server /usr/bin/hcb-server
COPY --from=package /pkg/usr/share/hcb/dist /usr/share/hcb/dist
COPY --from=package /pkg/usr/share/doc/hcb-server /usr/share/doc/hcb-server
COPY --from=package --chown=10001:10001 /pkg/var/lib/hcb /var/lib/hcb
ENV HCB_CONTAINER=docker \
    HCB_DATA_DIR=/var/lib/hcb \
    HCB_LISTEN=:8443 \
    HOME=/var/lib/hcb
USER 10001:10001
WORKDIR /var/lib/hcb
VOLUME /var/lib/hcb
EXPOSE 8443
HEALTHCHECK --interval=30s --timeout=10s --start-period=60s \
  CMD ["/usr/bin/hcb-server", "--healthcheck"]
ENTRYPOINT ["/usr/bin/hcb-server"]
