FROM docker.m.daocloud.io/alpine
ENV TZ Asia/Shanghai

WORKDIR /workspace

ADD bin/joylive-control-plane /workspace/

CMD mkdir -p /workspace/config
COPY config/ /workspace/config/
RUN chmod +x /workspace/joylive-control-plane

EXPOSE 8000
ENTRYPOINT ["./joylive-control-plane", "-conf", "./config/prod.yml"]