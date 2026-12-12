import { User } from "./identity"

export interface Post {
  id: number
  number: number
  slug: string
  title: string
  description: string
  createdAt: string
  status: string
  user: User
  hasVoted: boolean
  response: PostResponse | null
  votesCount: number
  commentsCount: number
  tags: string[]
  isApproved: boolean
}

export class PostStatus {
  constructor(public title: string, public value: string, public show: boolean, public closed: boolean, public filterable: boolean) {}

  public static Open = new PostStatus("Open", "open", false, false, true)
  public static Planned = new PostStatus("Planned", "planned", true, false, true)
  public static Started = new PostStatus("Started", "started", true, false, true)
  public static Completed = new PostStatus("Completed", "completed", true, true, true)
  public static Declined = new PostStatus("Declined", "declined", true, true, true)
  public static Duplicate = new PostStatus("Duplicate", "duplicate", true, true, true)
  public static Deleted = new PostStatus("Deleted", "deleted", false, true, true)
  // Amor à Esquerda fork: merged (done, not published yet), web (live on the website only), parked (on hold because of its cost)
  public static Merged = new PostStatus("Done, not published yet", "merged", true, false, true)
  public static Web = new PostStatus("Website only", "web", true, false, true)
  public static Parked = new PostStatus("Parked", "parked", true, false, true)

  public static Get(value: string): PostStatus {
    for (const status of PostStatus.All) {
      if (status.value === value) {
        return status
      }
    }
    throw new Error(`PostStatus not found for value ${value}.`)
  }

  public static All = [
    PostStatus.Open,
    PostStatus.Planned,
    PostStatus.Started,
    PostStatus.Merged,
    PostStatus.Web,
    PostStatus.Completed,
    PostStatus.Parked,
    PostStatus.Duplicate,
    PostStatus.Declined,
  ]

  // Amor à Esquerda fork: what the home page lists when no status is chosen in its filter, the ideas still open to
  // votes. Same list as homeStatuses in app/handlers/post.go.
  public static Home = [PostStatus.Open, PostStatus.Planned, PostStatus.Parked]
}

export interface PostResponse {
  user: User
  text: string
  respondedAt: Date
  original?: {
    number: number
    title: string
    slug: string
    status: string
  }
}

export interface ReactionCount {
  emoji: string
  count: number
  includesMe: boolean
}

export interface Comment {
  id: number
  content: string
  createdAt: string
  user: User
  attachments?: string[]
  reactionCounts?: ReactionCount[]
  editedAt?: string
  editedBy?: User
  isApproved: boolean
}

export interface Tag {
  id: number
  slug: string
  name: string
  color: string
  isPublic: boolean
}

export interface Vote {
  createdAt: Date
  user: {
    id: number
    name: string
    email: string
    avatarURL: string
  }
}

export interface InlineImage {
  bkey: string
  remove: boolean
}
