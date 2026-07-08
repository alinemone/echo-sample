package setup

import (
	errs "github.com/basalam/backbone-errors-go"
)

// Translator loads the Persian phrases used in client-facing error messages
// (resources/translation/phrases.json), mirroring setup/translator.py.
func Translator(cfg *Settings) (*errs.Translator, error) {
	return errs.NewTranslator(cfg.TranslationPath)
}
