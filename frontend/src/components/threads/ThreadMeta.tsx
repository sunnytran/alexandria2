import type { Thread } from "../../types/thread";

export function ThreadMeta({ thread, layout = "home" }: { thread: Thread; layout?: "home" | "board" }) {
  return <div className="meta">{layout === "home" && <><span>/{thread.board}/</span><i>•</i></>}<span>{thread.replies} replies</span><i>•</i><span>{thread.images} images</span>{layout === "board" && <><i>•</i><button className="share" type="button">Share</button></>}</div>;
}
