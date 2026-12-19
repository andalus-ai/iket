package main

// serverScaffoldOptions contains the values used to render a deployment scaffold.
// Docker-only values remain empty when generating a host-mode scaffold.
type serverScaffoldOptions struct {
	imageName        string
	adminPassword    string
	databasePassword string
	httpPort         string
	httpsPort        string
	enrollmentPort   string
	timezone         string
	currentUID       string
	currentGID       string
	withEnv          bool
	withSystemd      bool
}
