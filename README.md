# Go SOCKS5 Proxy

A lightweight, concurrent SOCKS5 proxy server written in Go. This tool acts as an intermediary, allowing clients to route their traffic through this server for privacy or network testing. It supports the standard SOCKS5 negotiation protocol with no auth, handles IPv4 and DNS requests, and efficiently performs bi-directional streaming. 

## How to Run

1. Start the Proxy

```bash
go run main.go
```

2. Browser Configuration
  * Go to Settings > Network Settings
  * Select Manual Proxy Configuration
  * Set SOCKS Host and Port to 1080
  * Ensure SOCKS v5 and Proxy DNS when using SOCKS v5 are checked
