package main

import (
	"context"
	"log"
	"os"

	"gommet-ls/lsp"
)

func main() {
	log.SetFlags(log.Lshortfile)
	
	ctx := context.Background()
	server := lsp.NewServer()
	
	if err := server.Run(ctx, os.Stdin, os.Stdout); err != nil {
		log.Fatal(err)
	}
}
