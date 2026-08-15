package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"golang.org/x/term"
)

func promptString(reader *bufio.Reader, title, defaultValue string, validate func(string) error) string {
	for {
		if defaultValue != "" {
			fmt.Printf("%s %s\n%s ", title, dim(fmt.Sprintf("(Default: %s)", defaultValue)), blue(">"))
		} else {
			fmt.Printf("%s\n%s ", title, blue(">"))
		}

		line, _ := reader.ReadString('\n')
		line = strings.TrimSpace(line)
		if line == "" && defaultValue != "" {
			line = defaultValue
		}

		if validate != nil {
			err := validate(line)
			if err != nil {
				fmt.Println(red(fmt.Sprintf("Invalid input: %v", err)))
				fmt.Println()
				continue
			}
		}

		fmt.Println()
		return line
	}
}

func readPasswordMasked() (string, error) {
	fd := int(os.Stdin.Fd())
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		return "", err
	}
	defer term.Restore(fd, oldState)

	var pw []byte
	buf := make([]byte, 1)

	for {
		n, err := os.Stdin.Read(buf)
		if err != nil || n == 0 {
			return "", err
		}
		switch b := buf[0]; b {
		case '\n', '\r':
			fmt.Print("\r\n")
			return string(pw), nil
		case 127, 8:
			if len(pw) > 0 {
				pw = pw[:len(pw)-1]
				fmt.Print("\b \b")
			}
		case 3:
			return "", errors.New("interrupted")
		default:
			pw = append(pw, b)
			fmt.Print("*")
		}
	}
}

func promptPassword(title string) string {
	for {
		fmt.Printf("%s\n%s ", title, blue(">"))
		password, err := readPasswordMasked()
		if err != nil {
			fmt.Println(red(fmt.Sprintf("Error reading password: %v", err)))
			fmt.Println()
			continue
		}
		if password == "" {
			fmt.Println(red("Cannot be empty. Please try again."))
			fmt.Println()
			continue
		}
		fmt.Println()
		return password
	}
}

func promptInt(reader *bufio.Reader, title, defaultValue string, validate func(string) error) int {
	s := promptString(reader, title, defaultValue, func(s string) error {
		_, err := strconv.Atoi(s)
		if err != nil {
			return errors.New("must be a valid integer")
		}
		if validate != nil {
			return validate(s)
		}
		return nil
	})
	n, _ := strconv.Atoi(s)
	return n
}

func promptBool(reader *bufio.Reader, title string, defaultValue bool) bool {
	def := "y/N"
	if defaultValue {
		def = "Y/n"
	}
	var result bool
	for {
		fmt.Printf("%s %s\n%s ", title, dim(fmt.Sprintf("(%s)", def)), blue(">"))
		line, _ := reader.ReadString('\n')
		line = strings.TrimSpace(strings.ToLower(line))

		switch line {
		case "":
			result = defaultValue
		case "y", "yes":
			result = true
		case "n", "no":
			result = false
		default:
			fmt.Println("Invalid input. Please enter 'y' or 'n'.")
			continue
		}
		break
	}

	fmt.Println()
	return result
}

// Prompt validation helper
func validateRequired(s string) error {
	if strings.TrimSpace(s) == "" {
		return errors.New("this field is required")
	}
	return nil
}

func validatePort(portStr string) error {
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return err
	}
	if port < 1 || port > 65535 {
		return errors.New("port must be between 1 and 65535")
	}
	return nil
}

func validatePositive(s string) error {
	n, err := strconv.Atoi(s)
	if err != nil {
		return err
	}
	if n < 1 {
		return errors.New("must be a positive integer")
	}
	return nil
}
