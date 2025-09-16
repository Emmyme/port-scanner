package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/lipgloss"
)

var (
	openPortStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("49"))
	headerStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("183")).Bold(true)
	serviceStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("117")).Italic(true)
	promptStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("212"))
	instructionStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("117")).Italic(true)
)

var commonPorts = map[int]string{
	21:    "FTP",
	22:    "SSH",
	23:    "Telnet",
	25:    "SMTP",
	53:    "DNS",
	80:    "HTTP",
	110:   "POP3",
	143:   "IMAP",
	443:   "HTTPS",
	993:   "IMAPS",
	995:   "POP3S",
	1433:  "MSSQL",
	3306:  "MySQL",
	3389:  "RDP",
	5432:  "PostgreSQL",
	5900:  "VNC",
	6379:  "Redis",
	8080:  "HTTP-Alt",
	8443:  "HTTPS-Alt",
	27017: "MongoDB",
}

func getUserInput(prompt, defaultValue string) string {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print(promptStyle.Render(fmt.Sprintf("%s [default: %s]: ", prompt, defaultValue)))

	input, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error reading input, using default:", defaultValue)
		return defaultValue
	}

	input = strings.TrimSpace(input)
	if input == "" {
		return defaultValue
	}

	return input
}

func getIntInput(prompt string, defaultValue int) int {
	defaultStr := strconv.Itoa(defaultValue)
	input := getUserInput(prompt, defaultStr)

	if value, err := strconv.Atoi(input); err == nil {
		return value
	}
	fmt.Print(promptStyle.Render(fmt.Sprintf("Invalid input, using default: %d\n", defaultValue)))
	return defaultValue
}

func getServiceName(port int) string {
	if service, exists := commonPorts[port]; exists {
		return service
	}
	return "Unknown"
}

func scanPort(hostname string, port int, timeout time.Duration) bool {
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", hostname, port), timeout)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

func worker(host string, ports <-chan int, results chan<- string, wg *sync.WaitGroup, timeout time.Duration) {
	defer wg.Done()
	for port := range ports {
		if scanPort(host, port, timeout) {
			service := getServiceName(port)
			portInfo := openPortStyle.Render(fmt.Sprintf("Port %d: OPEN", port))
			serviceInfo := serviceStyle.Render(fmt.Sprintf(" (%s)", service))
			results <- portInfo + serviceInfo
		}
	}
}

func scanPorts(host string, startPort, endPort, workers int, timeout time.Duration) {
	ports := make(chan int, workers)
	results := make(chan string)
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go worker(host, ports, results, &wg, timeout)
	}

	go func() {
		for port := startPort; port <= endPort; port++ {
			ports <- port
		}
		close(ports)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	fmt.Println()
	fmt.Println(headerStyle.Render(fmt.Sprintf("Scanning %s (ports %d-%d)", host, startPort, endPort)))
	fmt.Println()

	for result := range results {
		fmt.Println(result)
	}
}

func main() {
	fmt.Println()
	fmt.Print(headerStyle.Render("Port Scanner"))
	fmt.Println()
	fmt.Println()
	fmt.Print(instructionStyle.Render("Enter scanning parameters (press Enter for defaults):"))
	fmt.Println()
	fmt.Println()

	host := getUserInput("Host", "127.0.0.1")
	startPort := getIntInput("Start Port", 1)
	endPort := getIntInput("End Port", 1000)
	workers := getIntInput("Number of Workers", 100)

	timeout := time.Millisecond * 500

	if startPort > endPort {
		fmt.Println("Start port cannot be greater than end port. Swapping...")
		startPort, endPort = endPort, startPort
	}

	if startPort < 1 || endPort > 65535 {
		fmt.Println("Port numbers must be between 1 and 65535. Using defaults 1-1000.")
		startPort, endPort = 1, 1000
	}

	if workers < 1 {
		workers = 1
	}
	if workers > 2000 {
		fmt.Println("Worker count too large, changing to 2000 for safety.")
		workers = 2000
	}

	scanPorts(host, startPort, endPort, workers, timeout)

	fmt.Println()
}
