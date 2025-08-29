// SPDX-License-Identifier: GPL-2.0
#include <linux/bpf.h>
#include <linux/in.h>
#include <linux/socket.h>
#include <bpf/bpf_helpers.h>
#include <bpf/bpf_endian.h>

#define SOCK_STREAM 1

char LICENSE[] SEC("license") = "GPL";

const char target_comm[] = "myprocess";
const __u16 allowed_port = 4040;

static __always_inline int str_eq(const char *a, const char *b, int n) {
for (int i = 0; i < n; i++) {
if (a[i] != b[i]) return 0;
if (a[i] == '\0') break;
}
return 1;
}
SEC("cgroup/bind4")
int block_bind(struct bpf_sock_addr *sk)
{
    char comm[16];
    bpf_get_current_comm(&comm, sizeof(comm));
    bpf_printk("Process %s is trying to bind to port %d\n", comm, bpf_ntohs(sk->user_port));
    if (str_eq(comm, target_comm, sizeof(target_comm))) {
        if (sk->user_port != bpf_htons(allowed_port)) {
            return 0; 
        }
    }

    return 1; 
}


SEC("cgroup/connect4")
int check_connect4(struct bpf_sock_addr *ctx) {
    char comm[16];
    bpf_get_current_comm(&comm, sizeof(comm));
    
    __u16 port = bpf_ntohs(ctx->user_port);
    bpf_printk("CONNECT4: Process %s trying to connect to port %d (type=%d)", 
               comm, port, ctx->type);

    if (str_eq(comm, target_comm, 9)) {
        if (ctx->type == SOCK_STREAM) { 
            if (ctx->user_port == bpf_htons(allowed_port)) {
                return 1; 
            }
            bpf_printk("CONNECT4: BLOCKING TCP connection to port %d for %s", 
                       port, comm);
            return 0;
        } else {
            bpf_printk("CONNECT4: ALLOWING non-TCP connection to port %d for %s", 
                       port, comm);
        }
    }

    return 1; 
}
SEC("cgroup/bind6")
int block_bind6(struct bpf_sock_addr *ctx) {
    char comm[16];
    bpf_get_current_comm(&comm, sizeof(comm));
    bpf_printk("BIND6 HOOK FIRED: comm=%s", comm);

    if (str_eq(comm, target_comm, sizeof(target_comm))) {
        __u16 port = bpf_ntohs(ctx->user_port);
        bpf_printk("BIND6: port=%d", port);
        if (port != allowed_port) {
            bpf_printk("BIND6: BLOCKING port %d", port);
            return 0;
        }
    }
    return 1;
}
SEC("cgroup/connect6")
int check_connect6(struct bpf_sock_addr *ctx) {
    char comm[16];
    bpf_get_current_comm(&comm, sizeof(comm)); 
    __u16 port = bpf_ntohs(ctx->user_port);
    bpf_printk("CONNECT6: Process %s trying to connect to port %d (type=%d)", 
               comm, port, ctx->type);
    if (str_eq(comm, target_comm, 9)) {
        if (ctx->type == SOCK_STREAM) { 
            if (ctx->user_port == bpf_htons(allowed_port)) {
                return 1; 
            }
            bpf_printk("CONNECT6: BLOCKING TCP connection to port %d for %s", 
                       port, comm);
            return 0;
        } else {
            bpf_printk("CONNECT6: ALLOWING non-TCP connection to port %d for %s", 
                       port, comm);
        }
    }   
    return 1;
}