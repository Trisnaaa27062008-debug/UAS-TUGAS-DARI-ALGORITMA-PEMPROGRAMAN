package main

import (
	"fmt"
	"net/http"
)

const htmlPage = `
<!DOCTYPE html>
<html lang="id">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>Tic Tac Toe 5x5</title>

<style>
body {
    font-family: Arial, sans-serif;
    text-align: center;
    background: #1e293b;
    color: white;
}

h1 {
    color: #38bdf8;
}

#status {
    font-size: 22px;
    margin: 20px;
}

.board {
    display: grid;
    grid-template-columns: repeat(5, 65px);
    gap: 7px;
    justify-content: center;
}

.cell {
    width: 65px;
    height: 65px;
    background: #334155;
    border: 2px solid #38bdf8;
    border-radius: 10px;
    font-size: 30px;
    font-weight: bold;
    color: white;
    cursor: pointer;
}

.cell:hover {
    background: #475569;
}

button.restart {
    margin-top: 25px;
    padding: 12px 25px;
    background: #38bdf8;
    border: none;
    border-radius: 8px;
    font-size: 16px;
    cursor: pointer;
}
</style>
</head>

<body>

<h1>TIC TAC TOE 5 x 5</h1>
<p>2 Pemain | 5 Simbol Berurutan untuk Menang</p>

<div id="status">Giliran Pemain X</div>

<div class="board" id="board"></div>

<button class="restart" onclick="restartGame()">
Restart Game
</button>

<script>
let papan = Array(25).fill("");
let pemain = "X";
let gameSelesai = false;

const board = document.getElementById("board");
const status = document.getElementById("status");

function buatPapan() {
    board.innerHTML = "";

    for (let i = 0; i < 25; i++) {
        let cell = document.createElement("button");
        cell.className = "cell";
        cell.textContent = papan[i];
        cell.onclick = () => main(i);
        board.appendChild(cell);
    }
}

function cekMenang() {
    for (let r = 0; r < 5; r++) {
        for (let c = 0; c < 5; c++) {
            let i = r * 5 + c;

            if (papan[i] !== "") {
                let arah = [
                    [0, 1],  // Horizontal
                    [1, 0],  // Vertikal
                    [1, 1],  // Diagonal kanan
                    [1, -1]  // Diagonal kiri
                ];

                for (let [dr, dc] of arah) {
                    let menang = true;

                    for (let j = 1; j < 5; j++) {
                        let nr = r + dr * j;
                        let nc = c + dc * j;

                        if (
                            nr < 0 || nr >= 5 ||
                            nc < 0 || nc >= 5 ||
                            papan[nr * 5 + nc] !== papan[i]
                        ) {
                            menang = false;
                            break;
                        }
                    }

                    if (menang) return papan[i];
                }
            }
        }
    }

    return null;
}

function main(i) {
    if (gameSelesai || papan[i] !== "") return;

    papan[i] = pemain;

    buatPapan();

    let pemenang = cekMenang();

    if (pemenang) {
        status.textContent = "Pemain " + pemenang + " MENANG!";
        gameSelesai = true;
        return;
    }

    if (!papan.includes("")) {
        status.textContent = "Permainan Seri!";
        gameSelesai = true;
        return;
    }

    pemain = pemain === "X" ? "O" : "X";
    status.textContent = "Giliran Pemain " + pemain;
}

function restartGame() {
    papan = Array(25).fill("");
    pemain = "X";
    gameSelesai = false;
    status.textContent = "Giliran Pemain X";
    buatPapan();
}

buatPapan();
</script>

</body>
</html>
`

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, htmlPage)
	})

	fmt.Println("Game berjalan di http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
