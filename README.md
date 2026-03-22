# fastdu (Fast Disk Usage) 🚀

A high-performance, concurrent disk usage analyzer written in **Go**. Designed to quickly identify large files and directories on Windows systems using a worker-pool pattern and efficient goroutine management.



## Key Features
* **Highly Concurrent:** Uses a worker pool scaled to `NumCPU * 2` for maximum I/O throughput.
* **Adaptive Recursion:** Handles channel overflows by switching to direct recursion, preventing deadlocks.
* **Top-N Analytics:** Maintains a Min-Heap of the largest files and folders without storing the entire file tree in RAM.
* **Zero Dependencies:** Built using only the Go standard library.
* **Flexible CLI:** Supports both standard flags and quick positional arguments.

## Performance
`fastdu` leverages Windows MFT (Master File Table) caching and Go's light-weight threads (goroutines). 
* **Test Case:** Scanned a **290 GB** system drive (C:\) with hundreds of thousands of files.
* **Execution Time:** **~6.7 seconds** on a standard NVMe SSD.

## CLI Arguments & Flags

The utility is designed to be "all-terrain": it understands both classic Unix-style flags and quick positional arguments.

| Argument | Flag | Default | Description |
|:--- |:--- |:--- |:--- |
| **Path** | `-p` | `.` (current) | The directory you want to analyze. |
| **Limit** | `-n` | `20` | Number of top results to display. |

### Examples

**Standard mode:**
```bash
# Scan C: drive for top 50 heavy items
./fdu.exe /c 50



## Installation
Ensure you have Go installed, then clone and build:
```bash
git clone [https://github.com/freekopik/fastdu.git](https://github.com/freekopik/fastdu.git)
cd fastdu
go build -ldflags="-s -w" -o fdu.exe fastdu.go
