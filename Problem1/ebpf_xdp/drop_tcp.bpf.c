#include <linux/bpf.h>
#include <linux/in.h>
#include <linux/if_ether.h>
#include <linux/ip.h>
#include <linux/tcp.h>
#include <bpf/bpf_helpers.h>
#include <bpf/bpf_endian.h>

struct {
    __uint(type, BPF_MAP_TYPE_ARRAY);
    __uint(max_entries, 1);
    __type(key, __u32);
    __type(value, __u16);
} port_map SEC(".maps");

static __always_inline int parse_eth(void *data, void *data_end, __u16 *h_proto, __u64 *offset)
{
    struct ethhdr *eth = data;
    if ((void *)(eth + 1) > data_end)
        return -1;

    *h_proto = eth->h_proto;
    *offset = sizeof(*eth);

    if (*h_proto == bpf_htons(ETH_P_8021Q) || *h_proto == bpf_htons(ETH_P_8021AD)) {
        struct vlan_hdr {
            __be16 h_vlan_TCI;
            __be16 h_vlan_encapsulated_proto;
        } *vh;

        vh = data + *offset;
        if ((void *)(vh + 1) > data_end)
            return -1;

        *h_proto = vh->h_vlan_encapsulated_proto;
        *offset += sizeof(*vh);
    }

    return 0;
}

SEC("xdp")
int xdp_drop_tcp_port(struct xdp_md *ctx)
{
    void *data     = (void *)(long)ctx->data;
    void *data_end = (void *)(long)ctx->data_end;

    __u16 h_proto = 0;
    __u64 off = 0;
    if (parse_eth(data, data_end, &h_proto, &off) < 0)
        return XDP_PASS;

    if (h_proto != bpf_htons(ETH_P_IP))
        return XDP_PASS;

    struct iphdr *iph = data + off;
    if ((void *)(iph + 1) > data_end)
        return XDP_PASS;

    if (iph->protocol != IPPROTO_TCP)
        return XDP_PASS;

    __u64 ip_hlen = iph->ihl * 4;
    if (ip_hlen < sizeof(*iph))
        return XDP_PASS;

    if (data + off + ip_hlen > data_end)
        return XDP_PASS;

    struct tcphdr *tcph = (void *)iph + ip_hlen;
    if ((void *)(tcph + 1) > data_end)
        return XDP_PASS;

    __u32 key = 0;
    __u16 *portp = bpf_map_lookup_elem(&port_map, &key);
    if (!portp)
        return XDP_PASS;

    if (tcph->dest == bpf_htons(*portp)) {
        return XDP_DROP;
    }

    return XDP_PASS;
}

char _license[] SEC("license") = "GPL";
