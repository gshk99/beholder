FROM registry.red-soft.ru/ubi8/ubi

USER 0

RUN dnf install golang git-core rpm-build rpmdevtools gopls -y

RUN mkdir -p /workspace/{src,go} && \
    chown -R 1000:0 /workspace && \
    chmod -R g+rwX /workspace

USER 1000