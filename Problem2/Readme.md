# Problem statement 2
Write an eBPF code to allow traffic only at a specific TCP port (default 4040) for a given process name (for e.g, "myprocess"). All the traffic to all other ports for only that process should be dropped.

# eBPF Port Filtering Demo

A simple eBPF demonstration that filters TCP connections for a specific process using Linux cgroups.

## What it does
- Blocks TCP connections to port 8080 for the `myprocess` program
- Allows TCP connections to port 4040 for the `myprocess` program  
- Other processes are unaffected

## Quick Start

### 1. Setup (one-time)
```bash
make build
sudo ./cgroupt_setup.sh
```

### 2. Run the Demo (3 terminals)

**Terminal 1: Start eBPF Filter**
```bash
sudo ./cgroup_filter_loader
```
You should see: ` eBPF port filter active!`
![alt text](image.png)

**Terminal 2: Run Test Program**
```bash
echo $$ | sudo tee /sys/fs/cgroup/test-cgroup/cgroup.procs
./testprocess/myprocess
```
![alt text](image-1.png)
![alt text](image-2.png)

**Terminal 3: Watch eBPF Activity (optional)**
```bash
sudo cat /sys/kernel/debug/tracing/trace_pipe
```
![alt text](image-3.png)
### 3. Expected Results

The test program will show:
-  **Port 4040**: Server starts, connections succeed
-  **Port 8080**: Server binding blocked, connections fail

```
📊 FINAL RESULTS:
 Successful connections to port 4040: 5/5
 Successful connections to port 8080: 0/5

 eBPF selective filtering is working perfectly!
```

## Cleanup
```bash
sudo pkill -f myprocess
sudo rmdir /sys/fs/cgroup/test-cgroup
make clean
```

