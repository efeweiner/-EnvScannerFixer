package main

import (
    "fmt"
    "os"
    "strings"
)

var requiredEnvVars = []string{
    "GOOGLE_CSE_TOKEN",
    "SHODAN_API_KEY",
    "VIRUSTOTAL_KEY",
}

func checkEnvVars() {
    fmt.Println("[ENV CHECK]")
    for _, key := range requiredEnvVars {
        if os.Getenv(key) == "" {
            fmt.Printf("[MISSING] %s not set\n", key)
        } else {
            fmt.Printf("[OK] %s found\n", key)
        }
    }
}

func main() {
    args := strings.Join(os.Args[1:], " ")
    if strings.Contains(args, "--check-env") {
        checkEnvVars()
    }
}
