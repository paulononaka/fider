package handlers

import (
	"net/http"

	"github.com/getfider/fider/app/models/query"
	"github.com/getfider/fider/app/pkg/bus"
	"github.com/getfider/fider/app/pkg/env"
	"github.com/getfider/fider/app/pkg/web"
)

// RoadmapColumns are the statuses shown on the roadmap, in board order.
// Keep in sync with ROADMAP_COLUMNS in public/pages/Roadmap/Roadmap.page.tsx.
var RoadmapColumns = []string{"planned", "started", "merged", "web", "completed", "parked"}

// RoadmapPage renders the roadmap board. Pro tenants and self-hosted
// installations get the full data; other tenants render the page with no data
// so the client shows the upgrade call-to-action.
func RoadmapPage() web.HandlerFunc {
	return func(c *web.Context) error {
		props := web.Props{
			Page:  "Roadmap/Roadmap.page",
			Title: "Roadmap",
		}

		if env.IsSingleHostMode() || c.Tenant().IsPro {
			// Keep in sync with ROADMAP_DEFAULT_LIMIT on the client; the "Show more"
			// link uses posts.length >= limit as its heuristic and needs both ends
			// to agree on the initial cap.
			// Each view is also a status name and the prefix of its prop ("<view>Posts").
			searches := make([]*query.SearchPosts, len(RoadmapColumns))
			msgs := make([]bus.Msg, 0, len(RoadmapColumns)+1)
			for i, view := range RoadmapColumns {
				searches[i] = &query.SearchPosts{View: view, Limit: "10"}
				msgs = append(msgs, searches[i])
			}
			getAllTags := &query.GetAllTags{}
			msgs = append(msgs, getAllTags)

			if err := bus.Dispatch(c, msgs...); err != nil {
				return c.Failure(err)
			}

			data := web.Map{"tags": getAllTags.Result}
			for i, view := range RoadmapColumns {
				data[view+"Posts"] = searches[i].Result
			}
			props.Data = data
		}

		return c.Page(http.StatusOK, props)
	}
}
