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
	blue   = "\033[94m"
	white  = "\033[97m"
	bold   = "\033[1m"
)

var reader = bufio.NewReader(os.Stdin)
var scoreX, scoreO int

func input(prompt string) string {
	fmt.Print(yellow + prompt + reset)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

func clearScreen() {
	fmt.Print("\033[H\033[2J")
}

func line() {
	fmt.Println(cyan + "════════════════════════════════════════════" + reset)
}

func title() {
	fmt.Println(cyan + bold)
	fmt.Println("╔════════════════════════════════════════════╗")
	fmt.Println("║                                            ║")
	fmt.Println("║          ★ TIC TAC TOE GAME ★              ║")
	fmt.Println("║                                            ║")
	fmt.Println("║             NEON CYBERPUNK                 ║")
	fmt.Println("║                                            ║")
	fmt.Println("╚════════════════════════════════════════════╝")
	fmt.Println(reset)
}

func showProfile() {
	fmt.Println(pink + bold)
	fmt.Println("╔════════════════════════════════════════════╗")
	fmt.Println("║             DEVELOPER PROFILE              ║")
	fmt.Println("╠════════════════════════════════════════════╣")
	fmt.Println("║  NAME     : ARDI MUHAMMAD                  ║")
	fmt.Println("║  NIM      : D0426301                       ║")
	fmt.Println("║  LANGUAGE : GOLANG                         ║")
	fmt.Println("║  GAME     : TIC TAC TOE                    ║")
	fmt.Println("╚════════════════════════════════════════════╝")
	fmt.Println(reset)
}

func showScore() {
	fmt.Println()
	fmt.Println(cyan + bold + "       PLAYER X: " + fmt.Sprint(scoreX) + reset +
		pink + bold + "       PLAYER O: " + fmt.Sprint(scoreO) + reset)
	fmt.Println()
}

func showMenu() {
	fmt.Println(green + bold)
	fmt.Println("╔════════════════════════════════════════════╗")
	fmt.Println("║                 MAIN MENU                  ║")
	fmt.Println("╠════════════════════════════════════════════╣")
	fmt.Println("║                                            ║")
	fmt.Println("║       [1]  VS COMPUTER                     ║")
	fmt.Println("║       [2]  TWO PLAYERS                     ║")
	fmt.Println("║       [3]  RESET SCORE                     ║")
	fmt.Println("║       [4]  EXIT GAME                       ║")
	fmt.Println("║                                            ║")
	fmt.Println("╚════════════════════════════════════════════╝")
	fmt.Println(reset)
}

func chooseSize() int {
	for {
		clearScreen()
		title()

		fmt.Println(pink + bold + "         SELECT BOARD SIZE" + reset)
		fmt.Println()
		fmt.Println(cyan + "         [1] 4 x 4" + reset)
		fmt.Println(pink + "         [2] 5 x 5" + reset)
		fmt.Println(green + "         [3] 6 x 6" + reset)

		choice := input("\nPilih ukuran papan: ")

		switch choice {
		case "1":
			return 4
		case "2":
			return 5
		case "3":
			return 6
		default:
			fmt.Println(red + "Pilihan tidak valid!" + reset)
			time.Sleep(time.Second)
		}
	}
}

func createBoard(size int) [][]string {
	board := make([][]string, size)

	for i := range board {
		board[i] = make([]string, size)
	}

	return board
}

func drawBoard(board [][]string) {
	n := len(board)

	fmt.Println(cyan + bold + "\n                 GAME BOARD" + reset)
	fmt.Println()

	for i := 0; i < n; i++ {
		fmt.Print("       ")

		for j := 0; j < n; j++ {
			pos := i*n + j + 1

			value := fmt.Sprintf("%02d", pos)

			if board[i][j] == "X" {
				fmt.Print(cyan + bold + "[ X ]" + reset)
			} else if board[i][j] == "O" {
				fmt.Print(pink + bold + "[ O ]" + reset)
			} else {
				fmt.Print(white + "[" + value + "]" + reset)
			}
		}

		fmt.Println()
		fmt.Println()
	}

	fmt.Println()
}

func makeMove(board [][]string, pos int, player string) bool {
	n := len(board)

	if pos < 0 || pos >= n*n {
		return false
	}

	row := pos / n
	col := pos % n

	if board[row][col] != "" {
		return false
	}

	board[row][col] = player
	return true
}

func checkWinner(board [][]string, player string) bool {
	n := len(board)

	directions := [][2]int{
		{0, 1},
		{1, 0},
		{1, 1},
		{1, -1},
	}

	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {

			if board[r][c] != player {
				continue
			}

			for _, d := range directions {
				count := 0

				for k := 0; k < 4; k++ {
					nr := r + k*d[0]
					nc := c + k*d[1]

					if nr < 0 || nr >= n ||
						nc < 0 || nc >= n {
						break
					}

					if board[nr][nc] == player {
						count++
					} else {
						break
					}
				}

				if count == 4 {
					return true
				}
			}
		}
	}

	return false
}

func isDraw(board [][]string) bool {
	for _, row := range board {
		for _, cell := range row {
			if cell == "" {
				return false
			}
		}
	}

	return true
}

// AI: MENANG, BLOKIR LAWAN, LALU PILIH POSISI STRATEGIS
func computerMove(board [][]string) int {
	n := len(board)

	// Prioritas pertama: mencari kemenangan komputer
	// Prioritas kedua: menghalangi kemenangan pemain
	for _, player := range []string{"O", "X"} {
		for i := 0; i < n*n; i++ {
			if board[i/n][i%n] == "" {
				board[i/n][i%n] = "O"

				if player == "O" && checkWinner(board, "O") {
					board[i/n][i%n] = ""
					return i
				}

				board[i/n][i%n] = ""

				if player == "X" {
					board[i/n][i%n] = "X"

					if checkWinner(board, "X") {
						board[i/n][i%n] = ""
						return i
					}

					board[i/n][i%n] = ""
				}
			}
		}
	}

	// Prioritas ketiga: posisi tengah
	mid := n / 2
	centers := [][2]int{
		{mid, mid},
		{mid - 1, mid - 1},
		{mid - 1, mid},
		{mid, mid - 1},
	}

	for _, p := range centers {
		r, c := p[0], p[1]
		if r >= 0 && c >= 0 && r < n && c < n &&
			board[r][c] == "" {
			return r*n + c
		}
	}

	// Prioritas keempat: posisi kosong pertama
	for i := 0; i < n*n; i++ {
		if board[i/n][i%n] == "" {
			return i
		}
	}

	return -1
}

func playGame(mode string) {
	size := chooseSize()
	board := createBoard(size)
	current := "X"

	for {
		clearScreen()
		title()
		showScore()
		drawBoard(board)

		if mode == "1" && current == "O" {
			fmt.Println(yellow + "Komputer sedang berpikir..." + reset)
			time.Sleep(700 * time.Millisecond)

			move := computerMove(board)

			if move != -1 {
				makeMove(board, move, "O")
			}
		} else {
			fmt.Printf(green+"Giliran Player %s\n"+reset, current)

			text := input("Pilih kotak: ")
			value, err := strconv.Atoi(text)

			if err != nil || value < 1 || value > size*size {
				fmt.Println(red + "Input tidak valid!" + reset)
				time.Sleep(time.Second)
				continue
			}

			if !makeMove(board, value-1, current) {
				fmt.Println(red + "Kotak sudah terisi!" + reset)
				time.Sleep(time.Second)
				continue
			}
		}

		if checkWinner(board, current) {
			if current == "X" {
				scoreX++
			} else {
				scoreO++
			}

			clearScreen()
			title()
			showScore()
			drawBoard(board)

			fmt.Println(green + bold)
			fmt.Println("╔════════════════════════════════════════════╗")
			fmt.Printf("║          PLAYER %s BERHASIL MENANG!         ║\n", current)
			fmt.Println("╚════════════════════════════════════════════╝")
			fmt.Println(reset)
			break
		}

		if isDraw(board) {
			clearScreen()
			title()
			showScore()
			drawBoard(board)

			fmt.Println(yellow + bold + "PERTANDINGAN SERI!" + reset)
			break
		}

		if current == "X" {
			current = "O"
		} else {
			current = "X"
		}
	}

	input("\nTekan ENTER untuk kembali ke menu...")
}

func main() {
	for {
		clearScreen()
		title()
		showProfile()
		showScore()
		showMenu()

		choice := input("Pilih menu: ")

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
			fmt.Println("╔════════════════════════════════════════════╗")
			fmt.Println("║       THANK YOU FOR PLAYING!               ║")
			fmt.Println("║          GAME BY ARDI MUHAMMAD             ║")
			fmt.Println("╚════════════════════════════════════════════╝")
			fmt.Println(reset)
			return

		default:
			fmt.Println(red + "Pilihan tidak tersedia!" + reset)
			time.Sleep(time.Second)
		}
	}
}
