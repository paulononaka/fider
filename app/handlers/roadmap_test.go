package handlers_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/getfider/fider/app/handlers"
	"github.com/getfider/fider/app/models/entity"
	"github.com/getfider/fider/app/models/enum"
	"github.com/getfider/fider/app/models/query"
	. "github.com/getfider/fider/app/pkg/assert"
	"github.com/getfider/fider/app/pkg/bus"
	"github.com/getfider/fider/app/pkg/mock"
)

func TestRoadmapPage_SixColumns(t *testing.T) {
	RegisterT(t)

	statusOfView := map[string]enum.PostStatus{
		"planned":   enum.PostPlanned,
		"started":   enum.PostStarted,
		"merged":    enum.PostMerged,
		"web":       enum.PostWeb,
		"completed": enum.PostCompleted,
		"parked":    enum.PostParked,
	}

	views := []string{}
	bus.AddHandler(func(ctx context.Context, q *query.SearchPosts) error {
		views = append(views, q.View)
		Expect(q.Limit).Equals("10")
		q.Result = []*entity.Post{{Number: int(statusOfView[q.View]) + 100, Title: q.View, Status: statusOfView[q.View]}}
		return nil
	})
	bus.AddHandler(func(ctx context.Context, q *query.GetAllTags) error {
		return nil
	})

	proTenant := *mock.DemoTenant
	proTenant.IsPro = true

	code, page := mock.NewServer().
		OnTenant(&proTenant).
		ExecuteAsPage(handlers.RoadmapPage())

	Expect(code).Equals(http.StatusOK)
	Expect(page.Page).Equals("Roadmap/Roadmap.page")
	Expect(views).Equals([]string{"planned", "started", "merged", "web", "completed", "parked"})
	Expect(handlers.RoadmapColumns).Equals(views)

	for _, view := range views {
		posts, ok := page.Data[view+"Posts"].([]any)
		Expect(ok).IsTrue()
		Expect(posts).HasLen(1)
		post := posts[0].(map[string]any)
		Expect(post["status"]).Equals(view)
	}
}
