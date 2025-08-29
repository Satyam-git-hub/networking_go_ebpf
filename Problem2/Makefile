.PHONY: all build clean setup-cgroup help test-manual

EBPF_SOURCE = ebpf/cgroup_filter.bpf.c
LOADER_BINARY = cgroup_filter_loader
MYPROCESS_DIR = testprocess
MYPROCESS_BINARY = $(MYPROCESS_DIR)/myprocess
CGROUP_PATH = /sys/fs/cgroup/test-cgroup

all: build

build: build-ebpf build-loader build-myprocess
	@echo " All components built successfully!"

build-ebpf:
	@echo " Building eBPF program..."
	go generate ./...
	@echo " eBPF program compiled"

build-loader:
	@echo " Building eBPF loader..."
	go build -o $(LOADER_BINARY) .
	@echo " eBPF loader built: $(LOADER_BINARY)"

build-myprocess:
	@echo " Building myprocess..."
	cd $(MYPROCESS_DIR) && go build -o myprocess main.go
	@echo " Test process built: $(MYPROCESS_BINARY)"

setup-cgroup:
	@echo "  Setting up test cgroup..."
	sudo mkdir -p $(CGROUP_PATH)
	@echo " Cgroup created: $(CGROUP_PATH)"

clean:
	@echo " Cleaning up..."
	rm -f $(LOADER_BINARY)
	rm -f $(MYPROCESS_BINARY)
	rm -f bpf_*.go bpf_*.o
	sudo rmdir $(CGROUP_PATH) 2>/dev/null || true
	@echo " Cleanup complete"

deps:
	@echo " Installing Go dependencies..."
	go mod tidy
	cd $(MYPROCESS_DIR) && go mod tidy
	@echo " Dependencies installed"

test-setup: build setup-cgroup
	@echo " Ready for testing!"
	@echo ""
	@echo "Next steps:"
	@echo "1. Terminal 1: sudo ./$(LOADER_BINARY)"
	@echo "2. Terminal 2: echo \$\$ | sudo tee $(CGROUP_PATH)/cgroup.procs && ./$(MYPROCESS_BINARY)"
	@echo "3. Terminal 3: sudo dmesg -w | grep -E '(CONNECT4|CONNECT6|BIND6)'"

help:
	@echo "eBPF Port Filtering Project"
	@echo ""
	@echo "Available targets:"
	@echo "  build          - Build all components (eBPF + loader + myprocess)"
	@echo "  build-ebpf     - Build only eBPF program and generate Go bindings"
	@echo "  build-loader   - Build only the eBPF loader"
	@echo "  build-myprocess - Build only the test myprocess binary"
	@echo "  setup-cgroup   - Create test-cgroup for testing"
	@echo "  test-setup     - Build everything and setup cgroup (ready to test)"
	@echo "  deps           - Install/update Go dependencies"
	@echo "  clean          - Remove all generated files and cgroup"
	@echo "  help           - Show this help message"

check-root:
	@if [ "$$(id -u)" -ne 0 ]; then \
		echo " Root privileges required for cgroup operations"; \
		echo "Run: sudo make setup-cgroup"; \
		exit 1; \
	fi
