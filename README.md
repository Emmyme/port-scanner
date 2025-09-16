# Port Scanner

A simple TCP port scanner written in Go with terminal styling for learning purposes.

## About

This is a basic port scanner that demonstrates Go concurrency concepts using goroutines and channels. It performs TCP connect scans to check if ports are open on a target host and identifies common services.

## Features

- Concurrent port scanning using Go goroutines
- Interactive prompts with default values
- Service identification for common ports
- Colored terminal output using Lipgloss
- Input validation and safety checks

## Installation

### Prerequisites
- Go 1.19 or higher

### Setup
```bash
git clone https://github.com/Emmyme/port-scanner
cd port-scanner
go mod init port-scanner
go get github.com/charmbracelet/lipgloss
```

### Run
```bash
go run main.go
```

## Usage

Run the program and follow the interactive prompts:

```
Port Scanner

Enter scanning parameters (press Enter for defaults):

Host [default: 127.0.0.1]: 
Start Port [default: 1]: 
End Port [default: 1000]: 
```

The scanner will display open ports with their associated services:

```
Scanning 127.0.0.1 (ports 1-1000)

Port 22: OPEN (SSH)
Port 80: OPEN (HTTP)
Port 443: OPEN (HTTPS)
```

## Detected Services

The scanner recognizes these common services:
- Port 21: FTP
- Port 22: SSH  
- Port 23: Telnet
- Port 25: SMTP
- Port 53: DNS
- Port 80: HTTP
- Port 110: POP3
- Port 143: IMAP
- Port 443: HTTPS
- Port 993: IMAPS
- Port 995: POP3S
- Port 1433: MSSQL
- Port 3306: MySQL
- Port 3389: RDP
- Port 5432: PostgreSQL
- Port 5900: VNC
- Port 6379: Redis
- Port 8080: HTTP-Alt
- Port 8443: HTTPS-Alt
- Port 27017: MongoDB

## Technical Details

- **Scan Method**: TCP connect scans (full three-way handshake)
- **Concurrency**: Worker pool pattern with configurable worker count
- **Default Settings**: 100 workers, 500ms timeout
- **Network Protocol**: TCP only

## Safety and Ethics

**Important**: Only scan systems you own or have explicit permission to test.

### Safe targets for testing:
- 127.0.0.1 (localhost)
- Your own servers or lab environments

### Do not scan:
- Any system without permission
- Public websites or services
- Corporate networks
- Government systems

Unauthorized scanning may violate terms of service or local laws.

## Limitations

This is a basic learning tool with several limitations compared to professional tools:
- Only performs TCP connect scans (not stealthy)
- No UDP scanning capability
- Basic service detection (lookup table only)
- No operating system detection
- No advanced evasion techniques
- High network traffic generation

For professional use, consider tools like nmap which offer more features and better stealth capabilities.

## Dependencies

- [Lipgloss](https://github.com/charmbracelet/lipgloss) - Terminal styling

## License

This project is for educational purposes. Use responsibly and in compliance with applicable laws.
