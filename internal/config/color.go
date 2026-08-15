package config

import "fmt"

func colorize(code, text string) string {
	return fmt.Sprintf("\x1b[%sm%s\x1b[0m", code, text)
}

func red(text string) string  { return colorize("31", text) }
func blue(text string) string { return colorize("34", text) }
func dim(text string) string  { return colorize("2", text) }
