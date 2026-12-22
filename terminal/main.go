package main 

import (
	"ascii-art-web/engine"
	"fmt"
	"log"
	"os"
)

func main(){
	input, banner, err:= parseArgs(os.Args)
	if err!= nil {
		log.Fatal(err)
	}

	err= engine.VerifyInput(input, banner)
	if err!= nil {
		log.Fatal(err)
	}

	lines, err:= engine.LoadBanner(banner + ".txt")
	if err != nil{
		log.Fatal(err)
	}

	art:= engine.Render(lines, input)

	printArt(art)

}

func parseArgs(args []string) (string, string, error) {

	usage := "Usage: go run . [STRING] [BANNER]\n\nEX: go run . something standard"

	if len(args) < 2 || len(args) > 3 {
		return "", "", fmt.Errorf(usage)
	}

	input := args[1]

	banner := "standard"

	if len(args) == 3 {
		banner = args[2]
	}
	return input, banner, nil
}

func printArt(output string){
	fmt.Print(output)
}
