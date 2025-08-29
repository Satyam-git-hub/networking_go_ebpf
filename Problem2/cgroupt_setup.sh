#!/bin/bash

CGROUP_NAME="test-cgroup"
CGROUP_PATH="/sys/fs/cgroup/$CGROUP_NAME"

echo "Setting up cgroup for eBPF filtering test..."

# Check if running as root
if [ "$EUID" -ne 0 ]; then
    echo "Please run as root (required for cgroup management)"
    exit 1
fi

# Check if cgroup v2 is available
if [ ! -d "/sys/fs/cgroup" ]; then
    echo "Error: cgroup v2 not available at /sys/fs/cgroup"
    echo "Make sure your system supports cgroup v2"
    exit 1
fi

# Create the test cgroup
echo "1. Creating cgroup: $CGROUP_PATH"
mkdir -p "$CGROUP_PATH"

if [ ! -d "$CGROUP_PATH" ]; then
    echo "Failed to create cgroup directory"
    exit 1
fi

# Enable cgroup controllers if needed
echo "+cpu +memory" > /sys/fs/cgroup/cgroup.subtree_control 2>/dev/null || true

echo "2. Cgroup created successfully!"
echo "   Path: $CGROUP_PATH"

# Set permissions so non-root users can add processes (optional)
chown $(logname):$(logname) "$CGROUP_PATH/cgroup.procs" 2>/dev/null || true

echo "3. Cgroup setup complete!"
echo
echo "Usage examples:"
echo "  Run program in cgroup: sudo cgexec -g unified:$CGROUP_NAME ./your_program"
echo "  Add existing PID:      echo \$PID | sudo tee $CGROUP_PATH/cgroup.procs"
echo "  Remove cgroup:         sudo rmdir $CGROUP_PATH"
