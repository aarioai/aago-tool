env: local
timezone: Asia/Shanghai
timeFormat: "2006-02-01 15:04:05"
mock: 0
textConfigDirs: ./config/rsa
textConfigRsaChecks: app-1024,app-2048,app-4096
pprof: 0

configRoot: ./config
rateLimit: 100,500,1m,5m
viewRateLimit: 100,500,1m,5m
apiRateLimit: 100,500,1m,5m
viewsRoot: ./frontend/view
embRoot: ./storage/emb

log:
  level: debug
  bufferSize: 0
  dir: ./storage/log
  symlink: /var/log/app-{{PROJECT_NAME}}.log


# app:
#   test:
#     port: 80
#     grpc_port: 8000

# svc:
#   infra:
#     grpc_addr: 0.0.0.0
#     grpc_check_addr: host.docker.internal
#     grpc_port: 8000

driver:
  # consul:
  #   DEFAULT:
  #     scheme: http
  #     address: aa-consul:8500

  mongodb:
    DEFAULT:
      hosts: aa-mongodb:27017
      username: ""
      password: ""
      min_pool_size: 3
      max_pool_size: 100
    test:
      db: test

  mysql:
    DEFAULT:
      host: aa-mysql:3306
      user: ""
      password: ""
      tls: false
      timeout: 5s,5s,5s
      pool_max_idle_conns: 0
      pool_max_open_conns: 0
      pool_conn_max_life_time: 0
      pool_conn_max_idle_time: 0
    test:
      schema: test

  redis:
    DEFAULT:
      addr: aa-redis:6379
      password: ""
      db: 0
      dial_timeout: 5s
      timeout: 5s,3s,3s
      pool_timeout: 4s
      conn_max_idle_time: 30s
      max_retries: 3
      min_retry_backoff: 8ms
      max_retry_backoff: 512ms
    test:
      db: 15

  rabbitmq:
    DEFAULT:
      host: aa-rabbitmq:5672
      user: ""
      password: ""
      vhost: /
      channel_max: 64
      mqtt_user: ""
      mqtt_password: ""
