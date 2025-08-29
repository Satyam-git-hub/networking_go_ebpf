package main

//go:generate go run github.com/cilium/ebpf/cmd/bpf2go -cc clang -cflags "-O2 -g -Wall" bpf ./ebpf_xdp/drop_tcp.bpf.c

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"github.com/cilium/ebpf/link"
	"github.com/cilium/ebpf/rlimit"
)

var (
	ifaceName = flag.String("iface", "", "Network interface to attach XDP program (e.g. eth0)")
	portNum   = flag.Int("port", 4040, "TCP destination port to drop")
	mode      = flag.String("mode", "generic", "XDP attach mode: generic|driver|offload")
)

func parseXDPMode(s string) (link.XDPAttachFlags, error) {
	switch strings.ToLower(s) {
	case "generic", "skb":
		return link.XDPGenericMode, nil
	case "driver", "native":
		return link.XDPDriverMode, nil
	case "offload", "hw":
		return link.XDPOffloadMode, nil
	default:
		return 0, errors.New("invalid mode (use generic|driver|offload)")
	}
}

func main() {
	flag.Parse()

	if *ifaceName == "" {
		log.Fatalf("missing -iface (e.g. -iface eth0)")
	}
	if *portNum <= 0 || *portNum > 65535 {
		log.Fatalf("invalid -port: %s", strconv.Itoa(*portNum))
	}

	if err := rlimit.RemoveMemlock(); err != nil {
		log.Fatalf("rlimit: %v", err)
	}

	iface, err := net.InterfaceByName(*ifaceName)
	if err != nil {
		log.Fatalf("lookup iface %s: %v", *ifaceName, err)
	}

	attachFlags, err := parseXDPMode(*mode)
	if err != nil {
		log.Fatalf("mode: %v", err)
	}

	var objs bpfObjects
	if err := loadBpfObjects(&objs, nil); err != nil {
		log.Fatalf("loading BPF objects: %v", err)
	}
	defer objs.Close()

	// Configure the drop port via map update.
	key := uint32(0)
	port := uint16(*portNum)
	if err := objs.PortMap.Put(key, port); err != nil {
		log.Fatalf("updating port_map: %v", err)
	}

	l, err := link.AttachXDP(link.XDPOptions{
		Program:   objs.XdpDropTcpPort,
		Interface: iface.Index,
		Flags:     attachFlags,
	})
	if err != nil {
		log.Fatalf("attach XDP: %v", err)
	}
	defer l.Close()

	fmt.Printf("XDP program attached on %s (mode=%s); dropping TCP dst port %d\n", *ifaceName, *mode, *portNum)
	fmt.Println("Press Ctrl+C to detach and exit...")

	sigc := make(chan os.Signal, 1)
	signal.Notify(sigc, syscall.SIGINT, syscall.SIGTERM)
	<-sigc

	fmt.Println("Detaching XDP and exiting...")
}
