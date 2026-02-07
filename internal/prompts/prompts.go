package prompts

import (
	"fmt"

	"github.com/manavpandya/Goboilerplate/internal/config"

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
	ProjectName      string
	BackendChoice    string
	DatabaseChoice   string
	AuthChoice       string
	UseRefreshToken  bool
	IncludeCRUD      bool
	IncludeFrontend  bool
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
			Name: "UseRefreshToken",
			Prompt: &survey.Confirm{
				Message: "Use refresh token for longer sessions? (Google OAuth only)",
				Help:    "When yes, backend issues a refresh token so the frontend can get new access tokens without re-login. Only applies if you chose Google OAuth.",
				Default: false,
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

// DefaultDatabaseURL returns a default connection string for the given database and project name.
func DefaultDatabaseURL(db, projectName string) string {
	switch db {
	case config.DBPostgres:
		return "postgres://localhost:5432/" + projectName + "?sslmode=disable"
	case config.DBMySQL:
		return "root@tcp(localhost:3306)/" + projectName
	case config.DBMongoDB:
		return "mongodb://localhost:27017"
	default:
		return ""
	}
}

// EnvAnswers holds answers from AskEnv (field names match survey Name).
type EnvAnswers struct {
	PORT                 string
	DATABASE_URL         string
	GOOGLE_CLIENT_ID     string
	GOOGLE_CLIENT_SECRET string
}

// AskEnv prompts for env values when database or auth is selected. Returns a map of key=value for backend/.env.
func AskEnv(cfg *config.Config) (map[string]string, error) {
	env := make(map[string]string)

	qs := []*survey.Question{
		{
			Name: "PORT",
			Prompt: &survey.Input{
				Message: "Backend PORT:",
				Default: "8080",
			},
		},
	}

	if cfg.HasDatabase() {
		qs = append(qs, &survey.Question{
			Name: "DATABASE_URL",
			Prompt: &survey.Input{
				Message: "DATABASE_URL (" + databaseLabel(cfg.Database) + "):",
				Default: DefaultDatabaseURL(cfg.Database, cfg.ProjectName),
			},
		})
	}

	if cfg.HasAuth() {
		qs = append(qs,
			&survey.Question{
				Name: "GOOGLE_CLIENT_ID",
				Prompt: &survey.Input{
					Message: "Google OAuth Client ID:",
					Help:    "From Google Cloud Console → Credentials",
				},
			},
			&survey.Question{
				Name: "GOOGLE_CLIENT_SECRET",
				Prompt: &survey.Password{
					Message: "Google OAuth Client Secret:",
				},
			},
		)
	}

	var answers EnvAnswers
	if err := survey.Ask(qs, &answers); err != nil {
		return nil, err
	}

	if answers.PORT != "" {
		env["PORT"] = answers.PORT
	}
	if answers.DATABASE_URL != "" {
		env["DATABASE_URL"] = answers.DATABASE_URL
	}
	if answers.GOOGLE_CLIENT_ID != "" {
		env["GOOGLE_CLIENT_ID"] = answers.GOOGLE_CLIENT_ID
	}
	if answers.GOOGLE_CLIENT_SECRET != "" {
		env["GOOGLE_CLIENT_SECRET"] = answers.GOOGLE_CLIENT_SECRET
	}

	return env, nil
}

func databaseLabel(db string) string {
	switch db {
	case config.DBPostgres:
		return "PostgreSQL"
	case config.DBMySQL:
		return "MySQL"
	case config.DBMongoDB:
		return "MongoDB"
	default:
		return "None"
	}
}
