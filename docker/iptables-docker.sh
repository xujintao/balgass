#!/bin/bash
set -euo pipefail

while ! sudo iptables -L DOCKER-USER -n &>/dev/null; do
    sleep 1
done

RULES=(
    # pgsql
    "-s 172.17.0.0/16 -p tcp --dport 5432 -j ACCEPT"
    "-p tcp --dport 5432 -j DROP"
    # pgadmin
    "-s 172.17.0.0/16 -p tcp --dport 8084 -j ACCEPT"
    "-p tcp --dport 8084 -j DROP"
    # redis
    "-s 172.17.0.0/16 -p tcp --dport 6379 -j ACCEPT"
    "-p tcp --dport 6379 -j DROP"
    # server-game
    "-s 172.17.0.0/16 -p tcp --dport 8080 -j ACCEPT"
    "-p tcp --dport 8080 -j DROP"
    # server-connect
    "-s 172.17.0.0/16 -p udp --dport 55667 -j ACCEPT"
    "-p udp --dport 55667 -j DROP"
    "-s 172.17.0.0/16 -p tcp --dport 8081 -j ACCEPT"
    "-p tcp --dport 8081 -j DROP"
)

sudo iptables -F DOCKER-USER

for rule in "${RULES[@]}"; do
    # shellcheck disable=SC2086
    sudo iptables -A DOCKER-USER $rule
done
sudo iptables -A DOCKER-USER -j RETURN

for rule in "${RULES[@]}"; do
    # shellcheck disable=SC2086
    sudo iptables -C DOCKER-USER $rule
done
sudo iptables -C DOCKER-USER -j RETURN

sudo iptables -L DOCKER-USER -n --line-numbers
