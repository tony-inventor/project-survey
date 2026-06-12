package main

import (
	"fmt"

	"github.com/AlecAivazis/survey/v2"
)

func main() {
	// Override the default Select template to remove the help/footer line
	// (the default prints "[Use arrows to move, enter to select, type to filter]").
	survey.SelectQuestionTemplate = `{{- if .ShowHelp }}{{ .Help }}{{"\n"}}{{end}}{{ .Message }}{{ .FilterMessage }}{{"\n"}}{{- if .ShowAnswer}}{{ .Answer }}{{"\n"}}{{- else}}{{ range $ix, $choice := .PageEntries}}{{ if eq $ix $.SelectedIndex }}> {{else}}  {{end}}{{$choice.Value}}{{"\n"}}{{end}}{{end}}`

	var selectedItem string
	var subOption string

	prompt1 := &survey.Select{
		Message: "",
		Options: []string{"Search", "List", "Update"},
	}
	if err := survey.AskOne(prompt1, &selectedItem, survey.WithIcons(func(icons *survey.IconSet) {
		icons.Question = survey.Icon{Text: ""}
	})); err != nil {
		fmt.Printf("Prompt error: %v\n", err)
		return
	}

	// Build second prompt based on first answer
	var subOptions []string
	switch selectedItem {
	case "Search":
		subOptions = []string{"Page", "Database", "Type"}
	case "List":
		subOptions = []string{"Page", "Database"}
	case "Update":
		subOptions = []string{"Page"}
	}

	prompt2 := &survey.Select{
		Message: "",
		Options: subOptions,
	}
	if err := survey.AskOne(prompt2, &subOption, survey.WithIcons(func(icons *survey.IconSet) {
		icons.Question = survey.Icon{Text: ""}
	})); err != nil {
		fmt.Printf("Prompt error: %v\n", err)
		return
	}

	fmt.Printf("Final selection: %s → %s\n", selectedItem, subOption)
}