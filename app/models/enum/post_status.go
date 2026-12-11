package enum

//PostStatus is the status of a given post
type PostStatus int

var (
	//PostOpen is the default status
	PostOpen PostStatus
	//PostStarted is used when the post has been accepted and work is in progress
	PostStarted PostStatus = 1
	//PostCompleted is used when the post has been accepted and already implemented
	PostCompleted PostStatus = 2
	//PostDeclined is used when organizers decide to decline an post
	PostDeclined PostStatus = 3
	//PostPlanned is used when organizers have accepted an post and it's on the roadmap
	PostPlanned PostStatus = 4
	//PostDuplicate is used when the post has already been posted before
	PostDuplicate PostStatus = 5
	//PostDeleted is used when the post is completely removed from the site and should never be shown again
	PostDeleted PostStatus = 6
	//PostMerged is used when the work is merged but not yet published anywhere (Amor à Esquerda fork)
	PostMerged PostStatus = 7
	//PostWeb is used when the work is live on the website but not yet on the mobile apps (Amor à Esquerda fork)
	PostWeb PostStatus = 8
	//PostParked is used when the idea is on hold because of its cost; it stays open to votes (Amor à Esquerda fork)
	PostParked PostStatus = 9
	//PostUnknown is what an unknown status name parses to, so that validation can refuse it instead of silently reopening the post
	PostUnknown PostStatus = -1
)
var postStatusIDs = map[PostStatus]string{
	PostOpen:      "open",
	PostStarted:   "started",
	PostCompleted: "completed",
	PostDeclined:  "declined",
	PostPlanned:   "planned",
	PostDuplicate: "duplicate",
	PostDeleted:   "deleted",
	PostMerged:    "merged",
	PostWeb:       "web",
	PostParked:    "parked",
}

var postStatusNames = map[string]PostStatus{
	"open":      PostOpen,
	"started":   PostStarted,
	"completed": PostCompleted,
	"declined":  PostDeclined,
	"planned":   PostPlanned,
	"duplicate": PostDuplicate,
	"deleted":   PostDeleted,
	"merged":    PostMerged,
	"web":       PostWeb,
	"parked":    PostParked,
}

// MarshalText returns the Text version of the post status
func (status PostStatus) MarshalText() ([]byte, error) {
	return []byte(postStatusIDs[status]), nil
}

// UnmarshalText parse string into a post status
// An empty name stays "open", as before; an unknown name becomes PostUnknown,
// which every validation refuses (upstream Fider turned it into "open").
func (status *PostStatus) UnmarshalText(text []byte) error {
	if len(text) == 0 {
		*status = PostOpen
		return nil
	}
	parsed, ok := postStatusNames[string(text)]
	if !ok {
		*status = PostUnknown
		return nil
	}
	*status = parsed
	return nil
}

// IsValid returns true if the status is one of the known statuses
func (status PostStatus) IsValid() bool {
	_, ok := postStatusIDs[status]
	return ok
}

// Name returns the name of a post status
func (status PostStatus) Name() string {
	name, ok := postStatusIDs[status]
	if ok {
		return name
	}
	return "unknown"
}
