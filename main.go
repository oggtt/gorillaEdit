package main

import (
    "fmt"
    "os"
    "strings"
    "cs2goph/cssorce"
)

func main() {
    content, err := cssorce.LoadHello()
    if err != nil {
        fmt.Println("Error:", err)
        return
    }

    lines := strings.Split(content, "\n")
    firstLine := lines[0]

    otherContent, err := os.ReadFile("datacs/data.txt")
    if err != nil {
        fmt.Println("Error:", err)
        return
    }

    otherGo, err := os.ReadFile("datago/packagemain.txt")
    if err != nil {
        fmt.Println("Error:", err)
        return
    }

    otherLines := strings.Split(string(otherContent), "\n")
    otherFirstLine := otherLines[0]

    if firstLine == otherFirstLine {
        fmt.Println("Correct!!")
        fmt.Println(string(otherGo))
    }
}
