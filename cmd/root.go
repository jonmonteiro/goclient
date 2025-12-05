package cmd

import (
	"clihttp/internal/requester"
	"fmt"
	"os"
	"github.com/spf13/cobra"
)

var (
	method string
	data   string
	header []string
)

var rootCmd = &cobra.Command{
	Use:   "goclient [url]",
	Short: "Um cliente HTTP simples e rápido em Go",
	Long:  `goclient é uma ferramenta CLI para fazer requisições HTTP e inspecionar APIs.`,
	Args:  cobra.ExactArgs(1), 
	Run: func(cmd *cobra.Command, args []string) {
		url := args[0]
		
		resp, err := requester.Execute(url, method, data, header)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Erro: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Status: %d\n", resp.StatusCode)

		fmt.Println("\nResponse Body:")
		fmt.Println(string(resp.Body))
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&method, "method", "m", "GET", "Método HTTP (GET, POST, PUT, DELETE)")
	
	rootCmd.PersistentFlags().StringVarP(&data, "data", "d", "", "Corpo da requisição (JSON string)")
    
    rootCmd.PersistentFlags().StringArrayVarP(&header, "header", "H", []string{}, "Headers da requisição (pode usar várias vezes)")
}