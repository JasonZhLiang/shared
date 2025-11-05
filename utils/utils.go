package utils

import "fmt"

func Hello(name string) string {
    return fmt.Sprintf("Hello, %s! Greetings from shared module.", name)
}
