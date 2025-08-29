#!/usr/bin/env bash
set -euo pipefail

NS_NAME="${NS_NAME:-testns}"
VETH_HOST="${VETH_HOST:-veth-host}"
VETH_NS="${VETH_NS:-veth-ns}"

HOST_IP_CIDR="${HOST_IP_CIDR:-10.200.1.1/30}"
NS_IP_CIDR="${NS_IP_CIDR:-10.200.1.2/30}"
HOST_IP="${HOST_IP_CIDR%%/*}"  
NS_IP="${NS_IP_CIDR%%/*}"      

DNS_IP="${DNS_IP:-8.8.8.8}"

WAN_IF="${WAN_IF:-$(ip -4 route show default 2>/dev/null | awk '{print $5; exit}')}"

if [[ -z "${WAN_IF}" ]]; then
  echo "Failed to auto-detect default interface. Set WAN_IF=eth0 (or similar) and re-run."
  exit 1
fi

echo "[*] Using WAN_IF=${WAN_IF}"

ip netns add "${NS_NAME}" 2>/dev/null || true
ip -n "${NS_NAME}" link set lo up

ip link del "${VETH_HOST}" 2>/dev/null || true

ip link add "${VETH_HOST}" type veth peer name "${VETH_NS}"

ip link set "${VETH_NS}" netns "${NS_NAME}"

ip addr add "${HOST_IP_CIDR}" dev "${VETH_HOST}" 2>/dev/null || true
ip link set "${VETH_HOST}" up

ip -n "${NS_NAME}" addr add "${NS_IP_CIDR}" dev "${VETH_NS}" 2>/dev/null || true
ip -n "${NS_NAME}" link set "${VETH_NS}" up

ip -n "${NS_NAME}" route replace default via "${HOST_IP}" dev "${VETH_NS}"

mkdir -p "/etc/netns/${NS_NAME}"
echo "nameserver ${DNS_IP}" > "/etc/netns/${NS_NAME}/resolv.conf"

sysctl -w net.ipv4.ip_forward=1 >/dev/null

SUBNET_CIDR="10.200.1.0/30"

if command -v nft >/dev/null 2>&1; then
  nft list table ip nat >/dev/null 2>&1 || nft add table ip nat
  nft list chain ip nat postrouting >/dev/null 2>&1 || \
    nft 'add chain ip nat postrouting { type nat hook postrouting priority 100 ; }'
  if ! nft list ruleset | grep -q "oifname \"${WAN_IF}\" masquerade"; then
    nft add rule ip nat postrouting oifname "${WAN_IF}" masquerade
  fi
else
  iptables -t nat -C POSTROUTING -s "${SUBNET_CIDR}" -o "${WAN_IF}" -j MASQUERADE 2>/dev/null || \
    iptables -t nat -A POSTROUTING -s "${SUBNET_CIDR}" -o "${WAN_IF}" -j MASQUERADE
  iptables -C FORWARD -i "${WAN_IF}" -o "${VETH_HOST}" -j ACCEPT 2>/dev/null || \
    iptables -A FORWARD -i "${WAN_IF}" -o "${VETH_HOST}" -j ACCEPT
  iptables -C FORWARD -o "${WAN_IF}" -i "${VETH_HOST}" -j ACCEPT 2>/dev/null || \
    iptables -A FORWARD -o "${WAN_IF}" -i "${VETH_HOST}" -j ACCEPT
fi

echo "[*] Namespace ${NS_NAME} up:"
echo "    - Host end: ${VETH_HOST} ${HOST_IP_CIDR}"
echo "    - NS end:   ${VETH_NS} ${NS_IP_CIDR} (default via ${HOST_IP})"
echo "    - DNS in ns: ${DNS_IP}"
echo
echo "Test:"
echo "  ip netns exec ${NS_NAME} ping -c 2 ${HOST_IP}"
echo "  ip netns exec ${NS_NAME} ping -c 2 8.8.8.8"
echo "  ip netns exec ${NS_NAME} curl -I https://example.com (if curl present)"
