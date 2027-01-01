# Redis

Copy `.env.example` to `.env` and adjust `TZ` as needed. The `.env` file is
gitignored.

Run `./start.sh` from this directory. The `redis_data` Docker volume holds
persistent AOF data. Redis runs without a password and relies on host/Docker
network isolation (`docker/iptables-docker.sh`) to keep port `6379` private.
