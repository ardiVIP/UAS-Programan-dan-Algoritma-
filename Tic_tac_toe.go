package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	reset  = "\033[0m"
	cyan   = "\033[96m"
	pink   = "\033[95m"
	green  = "\033[92m"
	yellow = "\033[93m"
	red    = "\033[91m"
	bold   = "\033[1m"
)

var reader = bufio.NewReader(os.Stdin)
var board [9]string
var scoreX, scoreO int

var patterns = [8][3]int{
	{0, 1, 2}, {3, 4, 5}, {6, 7, 8},
	{0, 3, 6}, {1, 4, 7}, {2, 5, 8},
	{0, 4, 8}, {2, 4, 6},
}

// MEMBERSIHKAN LAYAR
func clearScreen() {
	fmt.Print("\033[H\033[2J")
}

// INPUT
func input(prompt string) string {
	fmt.Print(yellow + prompt + reset)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

// JUDUL GAME
func title() {
	fmt.Println(cyan + bold)
	fmt.Println("╔══════════════════════════════╗")
	fmt.Println("║       TIC TAC TOE GAME       ║")
	fmt.Println("║         NEON EDITION         ║")
	fmt.Println("╚══════════════════════════════╝")
	fmt.Println(reset)
}

// PROFIL DEVELOPER
func showProfile() {
	fmt.Println(pink + "╔══════════════════════════════════════╗")
	fmt.Println("║          DEVELOPER INFORMATION       ║")
	fmt.Println("║                                      ║")
	fmt.Println("║  NAME     : ARDI MUHAMMAD            ║")
	fmt.Println("║  NIM      : D0426301                 ║")
	fmt.Println("║  GAME     : TIC TAC TOE              ║")
	fmt.Println("║  LANGUAGE : GOLANG                   ║")
	fmt.Println("║                                      ║")
	fmt.Println("╚══════════════════════════════════════╝" + reset)
	fmt.Println()
}

// PAPAN PERMAINAN
func drawBoard() {
	fmt.Println()
	fmt.Println(cyan + bold + "          GAME BOARD" + reset)
	fmt.Println()

	fmt.Println("       +-----+-----+-----+")

	for row := 0; row < 3; row++ {
		fmt.Print("       |")

		for col := 0; col < 3; col++ {
			i := row*3 + col
			value := strconv.Itoa(i + 1)

			if board[i] == "X" {
				value = cyan + bold + "X" + reset
			} else if board[i] == "O" {
				value = pink + bold + "O" + reset
			}

			fmt.Print(" ", value, "   |")
		}

		fmt.Println()
		fmt.Println("       +-----+-----+-----+")
	}

	fmt.Println()
}

// MEMBUAT LANGKAH
func makeMove(position int, player string) bool {
	if position < 0 || position >= 9 {
		return false
	}

	if board[position] != "" {
		return false
	}

	board[position] = player
	return true
}

// CEK PEMENANG
func checkWinner(player string) bool {
	for _, pattern := range patterns {
		if board[pattern[0]] == player &&
			board[pattern[1]] == player &&
			board[pattern[2]] == player {
			return true
		}
	}

	return false
}

// CEK SERI
func isDraw() bool {
	for _, cell := range board {
		if cell == "" {
			return false
		}
	}

	return true
}

// MENENTUKAN LANGKAH TERBAIK KOMPUTER
func bestMove(player string) int {
	for i := 0; i < 9; i++ {
		if board[i] == "" {
			board[i] = player

			if checkWinner(player) {
				board[i] = ""
				return i
			}

			board[i] = ""
		}
	}

	return -1
}

// GILIRAN KOMPUTER
func computerMove() {
	fmt.Println(yellow + "\nKomputer sedang berpikir..." + reset)
	time.Sleep(700 * time.Millisecond)

	move := bestMove("O")

	// MENGHALANGI KEMENANGAN PLAYER X
	if move == -1 {
		move = bestMove("X")
	}

	// MEMILIH POSISI TENGAH
	if move == -1 && board[4] == "" {
		move = 4
	}

	// MEMILIH POSISI SUDUT
	if move == -1 {
		for _, pos := range []int{0, 2, 6, 8} {
			if board[pos] == "" {
				move = pos
				break
			}
		}
	}

	// MEMILIH KOTAK KOSONG
	if move == -1 {
		for i := 0; i < 9; i++ {
			if board[i] == "" {
				move = i
				break
			}
		}
	}

	if move != -1 {
		makeMove(move, "O")
	}
}

// MENAMPILKAN SKOR
func showScore() {
	fmt.Println(cyan, "PLAYER X:", scoreX, reset,
		" | ", pink, "PLAYER O:", scoreO, reset)
	fmt.Println()
}

// JALANNYA PERMAINAN
func playGame(mode string) {
	board = [9]string{}
	current := "X"

	for {
		clearScreen()
		title()
		showProfile()
		showScore()
		drawBoard()

		if mode == "1" && current == "O" {
			computerMove()
		} else {
			fmt.Printf("%sGiliran Player %s%s\n",
				green, current, reset)

			text := input("Pilih kotak (1-9): ")
			value, err := strconv.Atoi(text)

			if err != nil || value < 1 || value > 9 {
				fmt.Println(red + "Input tidak valid!" + reset)
				time.Sleep(time.Second)
				continue
			}

			position := value - 1

			if !makeMove(position, current) {
				fmt.Println(red + "Kotak sudah terisi!" + reset)
				time.Sleep(time.Second)
				continue
			}
		}

		// CEK PEMENANG
		if checkWinner(current) {
			if current == "X" {
				scoreX++
			} else {
				scoreO++
			}

			clearScreen()
			title()
			showProfile()
			showScore()
			drawBoard()

			fmt.Println(green + bold +
				"SELAMAT! PLAYER " + current + " MENANG!" + reset)
			break
		}

		// CEK SERI
		if isDraw() {
			clearScreen()
			title()
			showProfile()
			showScore()
			drawBoard()

			fmt.Println(yellow + "PERTANDINGAN SERI!" + reset)
			break
		}

		// GANTI GILIRAN
		if current == "X" {
			current = "O"
		} else {
			current = "X"
		}
	}

	fmt.Println()
	input("Tekan ENTER untuk kembali ke menu...")
}

// MENU UTAMA
func main() {
	for {
		clearScreen()
		title()
		showProfile()
		showScore()

		fmt.Println(green + bold + "========== MAIN MENU ==========" + reset)
		fmt.Println(green + "1. VS Komputer")
		fmt.Println("2. 2 Pemain")
		fmt.Println("3. Reset Skor")
		fmt.Println("4. Keluar" + reset)

		choice := input("\nPilih menu: ")

		switch choice {
		case "1":
			playGame("1")

		case "2":
			playGame("2")

		case "3":
			scoreX = 0
			scoreO = 0
			fmt.Println(green + "Skor berhasil direset!" + reset)
			time.Sleep(time.Second)

		case "4":
			clearScreen()
			fmt.Println(cyan + bold)
			fmt.Println("TERIMA KASIH SUDAH BERMAIN!")
			fmt.Println("GAME BY: ARDI MUHAMMAD")
			fmt.Println(reset)
			return

		default:
			fmt.Println(red + "Pilihan tidak tersedia!" + reset)
			time.Sleep(time.Second)
		}
	}
}
