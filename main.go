package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
	"unicode/utf8"
)

func setRawMode(enable bool) error {
	var arg string
	if enable {
		// バッファリング無効・エコー無効・Ctrl+C等のシグナルをそのままバイト列化
		arg = "-icanon -echo -isig"
	} else {
		arg = "icanon echo isig"
	}
	cmd := exec.Command("stty", strings.Split(arg, " ")...)
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func render(lines []string, cx, cy int) {
	// 画面クリア＋カーソルを左上へ
	fmt.Print("\x1b[2J\x1b[H")
	fmt.Print("[F1: 保存して終了 | Enter: 改行 | Backspace: 削除 | 矢印キー: 移動]\r\n")
	fmt.Print(strings.Repeat("-", 60) + "\r\n")

	for _, line := range lines {
		fmt.Print(line + "\r\n")
	}

	// ステータス行分(+2)をオフセットしてカーソル移動
	// 1-based座標なので +1
	row := cy + 3
	col := utf8.RuneCountInString(string([]rune(lines[cy])[:cx])) + 1
	fmt.Printf("\x1b[%d;%dH", row, col)
}

func readKey(buf []byte) (string, error) {
	n, err := os.Stdin.Read(buf)
	if err != nil || n == 0 {
		return "", err
	}
	b := buf[:n]

	// ESCシーケンス判定
	if b[0] == 0x1b {
		if n == 1 {
			// 単発ESCかシーケンスの続きか短時間だけ待つ
			_ = os.Stdin.SetReadDeadline(time.Now().Add(25 * time.Millisecond))
			extra := make([]byte, 16)
			m, _ := os.Stdin.Read(extra)
			_ = os.Stdin.SetReadDeadline(time.Time{})
			if m > 0 {
				b = append(b, extra[:m]...)
			}
		}
		s := string(b)
		switch {
		case s == "\x1bOP" || strings.HasPrefix(s, "\x1b[11~"):
			return "F1", nil
		case s == "\x1b[A":
			return "UP", nil
		case s == "\x1b[B":
			return "DOWN", nil
		case s == "\x1b[C":
			return "RIGHT", nil
		case s == "\x1b[D":
			return "LEFT", nil
		default:
			return "ESC", nil
		}
	}

	if b[0] == '\r' || b[0] == '\n' {
		return "ENTER", nil
	}
	if b[0] == 0x7f || b[0] == 0x08 {
		return "BACKSPACE", nil
	}
	return "RUNE:" + string(b), nil
}

func main() {
	outPath := "memo.txt"
	if len(os.Args) >= 2 {
		outPath = os.Args[1]
	}

	if err := setRawMode(true); err != nil {
		fmt.Fprintf(os.Stderr, "rawモード切替に失敗しました: %v\n", err)
		os.Exit(1)
	}
	defer func() {
		_ = setRawMode(false)
		fmt.Print("\x1b[2J\x1b[H")
	}()

	lines := [][]rune{{}}
	cx, cy := 0, 0
	buf := make([]byte, 32)

	for {
		strLines := make([]string, len(lines))
		for i, l := range lines {
			strLines[i] = string(l)
		}
		render(strLines, cx, cy)

		key, err := readKey(buf)
		if err != nil {
			break
		}

		switch key {
		case "F1":
			_ = setRawMode(false)
			content := strings.Join(strLines, "\n") + "\n"
			if err := os.WriteFile(outPath, []byte(content), 0644); err != nil {
				fmt.Fprintf(os.Stderr, "保存失敗: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("保存しました: %s\n", outPath)
			return

		case "ENTER":
			rest := append([]rune(nil), lines[cy][cx:]...)
			lines[cy] = lines[cy][:cx]
			newLines := make([][]rune, 0, len(lines)+1)
			newLines = append(newLines, lines[:cy+1]...)
			newLines = append(newLines, rest)
			newLines = append(newLines, lines[cy+1:]...)
			lines = newLines
			cy++
			cx = 0

		case "BACKSPACE":
			if cx > 0 {
				lines[cy] = append(lines[cy][:cx-1], lines[cy][cx:]...)
				cx--
			} else if cy > 0 {
				prevLen := len(lines[cy-1])
				lines[cy-1] = append(lines[cy-1], lines[cy]...)
				lines = append(lines[:cy], lines[cy+1:]...)
				cy--
				cx = prevLen
			}

		case "UP":
			if cy > 0 {
				cy--
				if cx > len(lines[cy]) {
					cx = len(lines[cy])
				}
			}
		case "DOWN":
			if cy < len(lines)-1 {
				cy++
				if cx > len(lines[cy]) {
					cx = len(lines[cy])
				}
			}
		case "LEFT":
			if cx > 0 {
				cx--
			} else if cy > 0 {
				cy--
				cx = len(lines[cy])
			}
		case "RIGHT":
			if cx < len(lines[cy]) {
				cx++
			} else if cy < len(lines)-1 {
				cy++
				cx = 0
			}

		default:
			if strings.HasPrefix(key, "RUNE:") {
				runes := []rune(strings.TrimPrefix(key, "RUNE:"))
				tail := append([]rune(nil), lines[cy][cx:]...)
				lines[cy] = append(lines[cy][:cx], runes...)
				lines[cy] = append(lines[cy], tail...)
				cx += len(runes)
			}
		}
	}
}
