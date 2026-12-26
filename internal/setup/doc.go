// Package setup creates history/about.md, preferences.yml and answers.yml on first run: the
// default question set (shared by `caddie init` and the agent), parsing
// and checking answers, rendering the files and validating them with the
// loaders every command uses. See docs/adr/0032-setup-init-and-schemas.md
// and 0044-ask-about-in-first-chat.md.
package setup
