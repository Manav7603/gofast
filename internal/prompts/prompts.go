package prompts

import (
	"fmt"

	"goboilerplate/internal/config"

	"github.com/AlecAivazis/survey/v2"
)

// Backend choices (display -> config).
const (
	BackendChoiceGin   = "Gin"
	BackendChoiceFiber = "Fiber"
	BackendChoiceEcho  = "Echo"
)

// Database choices.
const (
	DBChoiceNone     = "None"
	DBChoicePostgres = "PostgreSQL"
	DBChoiceMySQL    = "MySQL"
	DBChoiceMongoDB  = "MongoDB"
)

// Auth choices.
const (
	AuthChoiceNone   = "None"
	AuthChoiceGoogle = "Google OAuth"
)

var BackendToConfig = map[string]string{
	BackendChoiceGin:   config.BackendGin,
	BackendChoiceFiber: config.BackendFiber,
	BackendChoiceEcho:  config.BackendEcho,
}

var DatabaseToConfig = map[string]string{
	DBChoiceNone:     config.DBNone,
	DBChoicePostgres: config.DBPostgres,
	DBChoiceMySQL:    config.DBMySQL,
	DBChoiceMongoDB:   config.DBMongoDB,
}

var AuthToConfig = map[string]string{
	AuthChoiceNone:   config.AuthNone,
	AuthChoiceGoogle: config.AuthGoogle,
}

// Answers holds raw prompt answers before mapping to Config.
type Answers struct {
	ProjectName     string
	BackendChoice   string
	DatabaseChoice  string
	AuthChoice      string
	IncludeCRUD     bool
	IncludeFrontend bool
}

// Ask runs interactive prompts and returns answers.
func Ask() (*Answers, error) {
	a := &Answers{}

	qs := []*survey.Question{
		{
			Name: "ProjectName",
			Prompt: &survey.Input{
				Message: "Project name:",
				Default: "my-app",
			},
			Validate: func(ans interface{}) error {
				s := ans.(string)
				if len(s) == 0 {
					return fmt.Errorf("project name is required")
				}
				for _, c := range s {
					if c != '-' && c != '_' && !isAlnum(c) {
						return fmt.Errorf("project name can only contain letters, numbers, dashes, and underscores")
					}
				}
				return nil
			},
		},
		{
			Name: "BackendChoice",
			Prompt: &survey.Select{
				Message: "Select backend framework:",
				Options: []string{BackendChoiceGin, BackendChoiceFiber, BackendChoiceEcho},
				Default: BackendChoiceGin,
			},
		},
		{
			Name: "DatabaseChoice",
			Prompt: &survey.Select{
				Message: "Select database:",
				Options: []string{DBChoiceNone, DBChoicePostgres, DBChoiceMySQL, DBChoiceMongoDB},
				Default: DBChoiceNone,
			},
		},
		{
			Name: "AuthChoice",
			Prompt: &survey.Select{
				Message: "Select authentication:",
				Options: []string{AuthChoiceNone, AuthChoiceGoogle},
				Default: AuthChoiceNone,
			},
		},
		{
			Name: "IncludeCRUD",
			Prompt: &survey.Confirm{
				Message: "Include basic CRUD example?",
				Default: true,
			},
		},
		{
			Name: "IncludeFrontend",
			Prompt: &survey.Confirm{
				Message: "Include basic React frontend?",
				Default: true,
			},
		},
	}

	if err := survey.Ask(qs, a); err != nil {
		return nil, err
	}
	return a, nil
}

func isAlnum(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
}
