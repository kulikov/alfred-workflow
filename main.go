package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/kulikov/alfred-workflow/workflows"
	"gopkg.in/alecthomas/kingpin.v2"
)

var (
	version = "1.0"
	app     = kingpin.New("alfred-workflow", "Set of useful workflows for Alfred").Version(version)

	timestampConverter = app.Command("timestamp-converter", "Timestamp converter")
	timestampQuery     = timestampConverter.Arg("query", "Date or timestamp").Required().String()

	pwgen       = app.Command("pwgen", "Password generator")
	pwgenLength = pwgen.Arg("length", "Length").Default("24").Int()

	evmkeys = app.Command("evmkeys", "Generate Ethereum keys")

	translate      = app.Command("translate", "Translate text between languages")
	translateLang  = translate.Arg("lang", "Language pair (e.g. ru-en)").Required().String()
	translateText  = translate.Arg("text", "Text to translate").Required().String()
	translateModel = translate.Flag("model", "Model to use").Default("gpt-6-luna").String()

	ask       = app.Command("ask", "Ask OpenAI and print the plain-text answer")
	askPrompt = ask.Arg("prompt", "Prompt").Required().String()
	askModel  = ask.Flag("model", "Model to use").Default("gpt-6-luna").String()
	askEffort = ask.Flag("effort", "Reasoning effort").Default("none").String()
)

func main() {
	command := kingpin.MustParse(app.Parse(os.Args[1:]))

	if command == ask.FullCommand() {
		answer, err := workflows.AskOpenAI(*askModel, *askEffort, *askPrompt)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(answer)
		return
	}

	output := runCommand(command)

	result, _ := json.MarshalIndent(map[string]interface{}{"items": output}, "", "  ")

	fmt.Println(string(result))
}

func runCommand(command string) []workflows.Item {

	switch command {
	case timestampConverter.FullCommand():
		return workflows.ConvertTimestamp(*timestampQuery)

	case pwgen.FullCommand():
		return workflows.Pwgen(*pwgenLength)

	case evmkeys.FullCommand():
		return workflows.Evmkeys()

	case translate.FullCommand():
		return workflows.Translate(*translateLang, *translateText, *translateModel)
	}

	return make([]workflows.Item, 0)
}
