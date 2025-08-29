sudo ip netns del testns 2>/dev/null || true
sudo ip link del veth-host 2>/dev/null || true
