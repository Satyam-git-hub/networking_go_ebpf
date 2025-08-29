package main

import (
    "fmt"
    "log"
    "os"
    "os/signal"
    "syscall"

    "github.com/cilium/ebpf"
    "github.com/cilium/ebpf/link"
    "github.com/cilium/ebpf/rlimit"
)

//go:generate go run github.com/cilium/ebpf/cmd/bpf2go -cc clang -cflags "-O2 -g -Wall -Werror" bpf ./ebpf/cgroup_filter.bpf.c

const CGROUP_PATH = "/sys/fs/cgroup/test-cgroup"

func main() {
    if err := rlimit.RemoveMemlock(); err != nil {
        log.Fatal("Removing memlock limit:", err)
    }

    spec, err := loadBpf()
    if err != nil {
        log.Fatal("Loading eBPF spec:", err)
    }

    coll, err := ebpf.NewCollection(spec)
    if err != nil {
        log.Fatal("Creating eBPF collection:", err)
    }
    defer coll.Close()

    fmt.Println("Available eBPF programs:")
    for name := range coll.Programs {
        fmt.Printf("  - %s\n", name)
    }

    bindProg := coll.Programs["block_bind"]
    if bindProg == nil {
        log.Fatal("eBPF program 'block_bind' not found")
    }

    bindLink, err := link.AttachCgroup(link.CgroupOptions{
        Path:    CGROUP_PATH,
        Attach:  ebpf.AttachCGroupInet4Bind,
        Program: bindProg,
    })
    if err != nil {
        log.Fatal("Attaching bind4 cgroup program:", err)
    }
    defer bindLink.Close()

    connectProg := coll.Programs["check_connect4"]
    if connectProg == nil {
        log.Fatal("eBPF program 'check_connect4' not found")
    }

    connectLink, err := link.AttachCgroup(link.CgroupOptions{
        Path:    CGROUP_PATH,
        Attach:  ebpf.AttachCGroupInet4Connect,
        Program: connectProg,
    })
    if err != nil {
        log.Fatal("Attaching connect4 cgroup program:", err)
    }
    defer connectLink.Close()

    bind6Prog := coll.Programs["block_bind6"]
    bind6Link, err := link.AttachCgroup(link.CgroupOptions{
        Path:    CGROUP_PATH,
        Attach:  ebpf.AttachCGroupInet6Bind,
        Program: bind6Prog,
    })
    if err != nil {
        log.Printf("IPv6 bind attach failed: %v", err)
    } else {
        defer bind6Link.Close()
        log.Println(" IPv6 bind filter attached")
    }
    defer bind6Link.Close()

     connect6Prog := coll.Programs["check_connect6"]
    if connect6Prog == nil {
        log.Fatal("eBPF program 'check_connect6' not found")
    }

    connect6Link, err := link.AttachCgroup(link.CgroupOptions{
        Path:    CGROUP_PATH,
        Attach:  ebpf.AttachCGroupInet6Connect,
        Program: connect6Prog,
    })
    if err != nil {
        log.Fatal("Attaching connect6 cgroup program:", err)
    }
    defer connect6Link.Close()

    

    log.Printf(" eBPF port filter active!")
    log.Printf(" Cgroup: %s", CGROUP_PATH)
    log.Printf(" Target Process: myprocess")
    log.Printf(" Allowed Port: 4040") 
    log.Printf(" All other ports blocked for myprocess")
    log.Printf("Press Ctrl+C to stop\n")

    sig := make(chan os.Signal, 1)
    signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
    <-sig

    log.Println(" Shutting down eBPF port filter...")
}
