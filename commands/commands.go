package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&Inspire{},
	&DevUsers{},
	&DevPlacementS1Demo{},
	&DevAuthAlignmentS2Demo{},
	&DevLinkHostsS3Demo{},
	&DevLinkBlocklistS4Demo{},
	&DevSendingIPS5Demo{},
	&ExportBlocklists{},
}
