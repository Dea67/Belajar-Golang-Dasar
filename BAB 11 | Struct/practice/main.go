package main

import "fmt"

// Fungsi untuk mengubah Elo

func changeElo(p *Player) {
    p.Elo = 2800
}

type Player struct {
    Name   string
    Elo    int
    Active bool
}

func main() {

    // 1. Membuat Variabel dari Struct

    var player1 Player

    player1.Name = "GothamChess"
    player1.Elo = 2318
    player1.Active = true

    fmt.Println("Player 1 name:", player1.Name)
    fmt.Println("Elo:", player1.Elo)
    fmt.Println("Active:", player1.Active)

    // 2. Membuat Struct Literal

    player2 := Player{
        Name:   "Witty Alien",
        Elo:    2700,
        Active: true,
    }

    fmt.Println("Player 2 Name:", player2.Name)
    fmt.Println("Elo:", player2.Elo)
    fmt.Println("Active:", player2.Active)

    // 3. Pointer ke struct
	
    changeElo(&player1)

    fmt.Println("Player 1 Elo after change:", player1.Elo)
}