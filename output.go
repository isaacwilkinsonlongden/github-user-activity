package main

import (
	"fmt"

	"github.com/isaacwilkinsonlongden/github-user-activity/internal/ghapi"
)

func printEvents(events []ghapi.Event) {
	for _, event := range events {
		switch event.Type {

		case "PushEvent":
			fmt.Printf("Pushed to %s\n", event.Repo.Name)

		case "PullRequestEvent":
			fmt.Printf("Pull request %s in %s\n",
				event.Payload.Action,
				event.Repo.Name,
			)

		case "IssuesEvent":
			fmt.Printf("Issue %s in %s\n",
				event.Payload.Action,
				event.Repo.Name,
			)

		case "IssueCommentEvent":
			fmt.Printf("Commented on issue in %s\n",
				event.Repo.Name,
			)

		case "CreateEvent":
			fmt.Printf("Created %s in %s\n",
				event.Payload.RefType,
				event.Repo.Name,
			)

		case "DeleteEvent":
			fmt.Printf("Deleted %s in %s\n",
				event.Payload.RefType,
				event.Repo.Name,
			)

		case "ForkEvent":
			fmt.Printf("Forked %s\n", event.Repo.Name)

		case "WatchEvent":
			fmt.Printf("Starred %s\n", event.Repo.Name)

		default:
			fmt.Printf("Did %s in %s\n",
				event.Type,
				event.Repo.Name,
			)
		}
	}
}
