package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/Gatumbac/nand"
)

func runREPL(ctx context.Context, agent *nand.Agent, opts cliOptions, reader *bufio.Reader, stdout, stderr io.Writer) error {
	session := agent.NewSession()

	fmt.Fprintf(stderr, "%snand%s %s(%s)%s — escribe /help para ver comandos, /exit para salir.\n",
		ansiBold, ansiReset, ansiDim, opts.model, ansiReset)

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		fmt.Fprintf(stderr, "\n%snand>%s ", ansiBold+ansiCyan, ansiReset)

		line, err := reader.ReadString('\n')
		if err != nil && len(line) == 0 {
			if err == io.EOF {
				fmt.Fprintln(stderr)
				return nil
			}
			return err
		}

		input := strings.TrimSpace(line)
		if input == "" {
			if err == io.EOF {
				fmt.Fprintln(stderr)
				return nil
			}
			continue
		}

		if handled, exit := handleREPLCommand(input, session, stderr); handled {
			if exit {
				return nil
			}
			continue
		}

		res, runErr := session.Send(ctx, input)
		if runErr != nil {
			fmt.Fprintf(stderr, "%serror: %v%s\n", ansiRed, runErr, ansiReset)
			if err == io.EOF {
				return nil
			}
			continue
		}

		if opts.showStats {
			printStats(stderr, res.Turns, res.Usage, res.CostUSD)
		}
		fmt.Fprintln(stdout, res.Reply)

		if err == io.EOF {
			return nil
		}
	}
}

func handleREPLCommand(input string, session *nand.Session, out io.Writer) (handled bool, exit bool) {
	switch strings.ToLower(input) {
	case "/exit", "/quit":
		return true, true
	case "/clear":
		session.Reset()
		fmt.Fprintf(out, "%sHistorial reiniciado.%s\n", ansiDim, ansiReset)
		return true, false
	case "/stats":
		printStats(out, session.Turns(), session.Usage(), session.CostUSD())
		return true, false
	case "/help":
		fmt.Fprintf(out, "%sComandos:%s /help, /stats, /clear, /exit\n", ansiDim, ansiReset)
		return true, false
	default:
		return false, false
	}
}

func printStats(out io.Writer, turns int, usage nand.Usage, costUSD float64) {
	fmt.Fprintf(out, "%sturns=%d tokens(in=%d out=%d total=%d) cost=$%.6f%s\n",
		ansiDim, turns, usage.InputTokens, usage.OutputTokens, usage.TotalTokens, costUSD, ansiReset)
}
