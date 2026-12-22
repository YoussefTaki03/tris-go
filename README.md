# Tris in Go (terminale)

Gioco del tris contro il computer, solo da terminale. Tu sei la **X**, il computer la **O**.

## Come gioca il computer

Tre passi, in questo ordine:

1. Se può fare tris, lo fa.
2. Se tu stai per fare tris, ti blocca.
3. Altrimenti mette la O in una casella libera a caso.

## Come si avvia

Serve Go installato.

```bash
go run main.go
```

Il gioco chiede due numeri: la riga e la colonna, da 0 a 2.

```
  0 1 2
0 [X   O]
1 [    ]
2 [    ]
Turno del giocatore X. Inserisci riga (0-2): 1
Inserisci colonna (0-2): 1
```

## Come si gioca

| Casella | Riga | Colonna |
|---|---|---|
| In alto a sinistra | 0 | 0 |
| Centro | 1 | 1 |
| In basso a destra | 2 | 2 |

Se scrivi un numero fuori misura, o una casella già occupata, il gioco chiede di nuovo la mossa.

## Tecnologie

- Go, solo libreria standard: `fmt`, `math/rand`, `time`
- Nessun database, nessun server: gira tutto nel terminale

## Struttura

Tutto in un file, `main.go`:

| Funzione | Cosa fa |
|---|---|
| `printBoard` | Disegna la griglia |
| `checkWin` | Controlla se un giocatore ha fatto tris |
| `isBoardFull` | Controlla se è pareggio |
| `tryWinOrBlock` | Cerca una linea da chiudere o da bloccare |
| `computerMove` | Decide la mossa del computer |
| `main` | Il giro del gioco |
