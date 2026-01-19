package ocstack

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	
	"golang.org/x/term"
)

var Reset = "\033[0m"
var Red = "\033[31m"
var Green = "\033[32m"
var Yellow = "\033[33m"
var Blue = "\033[34m"
var Magenta = "\033[35m"
var Cyan = "\033[36m"
var Gray = "\033[37m"
var White = "\033[97m"

func TermHelper(cmd string) {
	if cmd == "" {
		fmt.Println("----")
		fmt.Println("Available Commands :> ")
		fmt.Println("1. /quit ")
		fmt.Println("2. /template ")
		fmt.Println("3. /namespace ")
		fmt.Println("4. /config ")
		fmt.Println("5. /mcp ")
		fmt.Println("----")
	} else {
		fmt.Println("----")
		help(cmd)
	}
}

func TermHeader(profile string) {
	fmt.Println("----")
	fmt.Println("Hello, ocstack!")
	fmt.Printf("Agent profile: %s\n", profile)
	fmt.Println("----")
	fmt.Println("I :> Run /help to get a list of available commands")
}

func ShowWarn(s string) {
	fmt.Printf("%s%s%s\n", Red, s, Reset)
}

func help(cmd string) {
	switch {
	case cmd == "template":
		fmt.Println("Usage: /template <profile>")
		// TODO: Print available profiles
	case cmd == "namespace":
		fmt.Println("Usage: /namespace <ns>")
	case cmd == "config":
		fmt.Println("Usage: /config")
	case cmd == "mcp":
		fmt.Println("Usage: /mcp <command>")
		fmt.Println("Commands:")
		fmt.Println("  connect <server-type> - Connect to MCP server (filesystem, brave-search, sqlite)")
		fmt.Println("  disconnect - Disconnect from MCP server")
		fmt.Println("  tools - List available tools")
	default:
	}
}

// History manages command history with file persistence
type History struct {
	commands []string
	index    int
	current  string
	filePath string
}

// NewHistory creates a new history instance and loads from file
func NewHistory() *History {
	homeDir, _ := os.UserHomeDir()
	filePath := filepath.Join(homeDir, ".ocstack_history")
	
	h := &History{
		commands: make([]string, 0),
		index:    -1,
		filePath: filePath,
	}
	
	h.load()
	return h
}

// load reads commands from history file
func (h *History) load() {
	file, err := os.Open(h.filePath)
	if err != nil {
		return // File doesn't exist yet, that's ok
	}
	defer file.Close()
	
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			h.commands = append(h.commands, line)
		}
	}
	h.index = len(h.commands)
}

// save writes commands to history file
func (h *History) save() {
	file, err := os.Create(h.filePath)
	if err != nil {
		return // Fail silently
	}
	defer file.Close()
	
	writer := bufio.NewWriter(file)
	for _, cmd := range h.commands {
		fmt.Fprintln(writer, cmd)
	}
	writer.Flush()
}

// Add appends a new command to history
func (h *History) Add(command string) {
	command = strings.TrimSpace(command)
	if command == "" {
		return
	}
	
	// Don't add duplicates
	if len(h.commands) == 0 || h.commands[len(h.commands)-1] != command {
		h.commands = append(h.commands, command)
		h.save()
	}
	h.index = len(h.commands) // Reset to end
}

// Previous moves to previous command in history
func (h *History) Previous() string {
	if len(h.commands) == 0 {
		return ""
	}
	if h.index > 0 {
		h.index--
	}
	if h.index < len(h.commands) {
		return h.commands[h.index]
	}
	return ""
}

// Next moves to next command in history
func (h *History) Next() string {
	if len(h.commands) == 0 {
		return ""
	}
	if h.index < len(h.commands) {
		h.index++
	}
	if h.index >= len(h.commands) {
		h.index = len(h.commands)
		return h.current // Return the current input being typed
	}
	return h.commands[h.index]
}

// SetCurrent saves the currently typed input before navigating history
func (h *History) SetCurrent(input string) {
	h.current = input
}

// drawLine clears and redraws the current line with proper cursor positioning
func drawLine(line string, cursor int, prevLineLen int) {
	prompt := "Q :> "
	
	// Get terminal width to calculate how many lines we need to clear
	termWidth := 80 // Default fallback
	if width, _, err := term.GetSize(int(os.Stdout.Fd())); err == nil && width > 0 {
		termWidth = width
	}
	
	// Calculate how many lines the previous content used
	prevTotalLen := len(prompt) + prevLineLen
	linesToClear := (prevTotalLen-1)/termWidth + 1
	
	// Move cursor up and clear each line that the previous content used
	if linesToClear > 1 {
		fmt.Printf("\033[%dA", linesToClear-1) // Move up (linesToClear-1) lines
	}
	
	// Clear from cursor down to ensure we clear all previous content
	fmt.Print("\r\033[J") // Clear from cursor to end of screen
	
	// Now print the prompt and content
	fmt.Print(prompt)
	
	if line != "" {
		// Remove any newlines that might have crept in
		cleanLine := strings.ReplaceAll(line, "\n", "")
		cleanLine = strings.ReplaceAll(cleanLine, "\r", "")
		fmt.Print(cleanLine)
	}
	
	// Position cursor correctly
	col := len(prompt) + cursor + 1
	fmt.Printf("\033[%dG", col)
}

// handleKeys processes arrow key input and returns updated state
func handleKeys(h *History, h_index int, cursor int, currentLine string) (string, int, int, error) {
	buf := make([]byte, 1)
	_, err := os.Stdin.Read(buf)
	if err != nil {
		return "", h_index, cursor, err
	}
	
	switch buf[0] {
	case 65: // Up arrow
		if len(h.commands) == 0 {
			return currentLine, h_index, cursor, nil
		}
		if h_index > 0 {
			h_index--
		} else if h_index >= len(h.commands) {
			h_index = len(h.commands) - 1
		}
		if h_index < len(h.commands) && h_index >= 0 {
			newLine := h.commands[h_index]
			// Clean the line from history to remove any control characters
			cleanLine := strings.ReplaceAll(newLine, "\n", "")
			cleanLine = strings.ReplaceAll(cleanLine, "\r", "")
			// Set cursor to end of actual line, not truncated display
			cursor = len(cleanLine)
			return cleanLine, h_index, cursor, nil
		}
		
	case 66: // Down arrow
		if len(h.commands) == 0 {
			return currentLine, h_index, cursor, nil
		}
		if h_index < len(h.commands)-1 {
			h_index++
			newLine := h.commands[h_index]
			// Clean the line from history to remove any control characters
			cleanLine := strings.ReplaceAll(newLine, "\n", "")
			cleanLine = strings.ReplaceAll(cleanLine, "\r", "")
			cursor = len(cleanLine)
			return cleanLine, h_index, cursor, nil
		} else {
			// At end of history, return to current input
			h_index = len(h.commands)
			return "", h_index, 0, nil
		}
		
	case 67: // Right arrow
		if cursor < len(currentLine) {
			cursor++
		}
		return currentLine, h_index, cursor, nil
		
	case 68: // Left arrow
		if cursor > 0 {
			cursor--
		}
		return currentLine, h_index, cursor, nil
	}
	
	return currentLine, h_index, cursor, nil
}

// PrintPrompt prints the command prompt
func PrintPrompt() {
	fmt.Print("Q :> ")
}

// ReadInputWithHistory provides readline-like input with history and arrow key support
func ReadInputWithHistory(history *History) (string, error) {
	fd := int(os.Stdin.Fd())
	
	// Check if stdin is a terminal
	if !term.IsTerminal(fd) {
		// Fallback to simple input for non-terminal use
		reader := bufio.NewReader(os.Stdin)
		line, err := reader.ReadString('\n')
		if err != nil {
			return "", err
		}
		line = strings.TrimSpace(line)
		if line != "" {
			history.Add(line)
		}
		return line, nil
	}
	
	// Enable raw mode
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		return "", err
	}
	defer term.Restore(fd, oldState)
	
	cursor := 0
	h_index := len(history.commands)
	var line string = ""
	var prevLineLen int = 0
	
	for {
		buf := make([]byte, 1)
		_, err := os.Stdin.Read(buf)
		if err != nil {
			return "", err
		}
		
		// Handle Ctrl+C or Ctrl+D
		if buf[0] == 3 || buf[0] == 4 {
			// Restore terminal state before exiting
			term.Restore(fd, oldState)
			fmt.Print("\n") // Add newline for clean output
			os.Exit(1)
		}
		
		// Backspace
		if buf[0] == 127 {
			if cursor > 0 {
				curLine := []rune(line)
				curLine = append(curLine[:cursor-1], curLine[cursor:]...)
				cursor--
				line = string(curLine)
				drawLine(line, cursor, prevLineLen)
				prevLineLen = len(line)
				continue
			}
		}
		
		// Check for escape sequences (arrow keys)
		if buf[0] == 27 {
			// Read next byte to complete the escape sequence
			_, err := os.Stdin.Read(buf)
			if err != nil {
				return "", err
			}
			if buf[0] == 91 { // '['
				// This is an arrow key sequence
				line, h_index, cursor, _ = handleKeys(history, h_index, cursor, line)
				drawLine(line, cursor, prevLineLen)
				prevLineLen = len(line)
				continue
			}
		}
		
		// Regular printable characters
		if buf[0] >= 32 && buf[0] < 127 {
			if cursor == len(line) {
				// Append at end - no need to trim since we're building the line
				line = line + string(buf[0])
			} else {
				// Insert at cursor position
				runes := []rune(line)
				newRunes := make([]rune, len(runes)+1)
				copy(newRunes[:cursor], runes[:cursor])
				newRunes[cursor] = rune(buf[0])
				copy(newRunes[cursor+1:], runes[cursor:])
				line = string(newRunes)
			}
			cursor++
			drawLine(line, cursor, prevLineLen)
			prevLineLen = len(line)
			continue
		}
		
		// Enter key
		if buf[0] == 13 {
			cursor = 0
			// Add \r before \n to ensure proper line alignment
			fmt.Print("\r\n")
			if strings.TrimSpace(line) != "" {
				history.Add(line)
			}
			return line, nil
		}
	}
}
