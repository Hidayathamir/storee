package validatorkit

import (
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/go-playground/validator/v10"
)

var Validate = validator.New()

func SetupValidator(cfg *config.Config) {
	Validate = validator.New()
}
