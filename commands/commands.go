package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&Inspire{},
	&DevUsers{},
	&DevPlacementS1Demo{},
	&DevAuthAlignmentS2Demo{},
	&DevUnsubscribeS6Demo{},
	&ExportBlocklists{},
}
