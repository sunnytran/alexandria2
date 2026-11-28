import type { Thread } from "../../types/thread";
import { ThreadMeta } from "./ThreadMeta";
import { Image } from "../ui/Image";

export function ThreadCard({ thread, layout = "home" }: { thread: Thread; layout?: "home" | "board" }) {
  if (layout === "board") {
    return (
      <article className="threadCard board">
        {thread.image ? <Image className="thumb" asset={thread.image} /> : <div className="thumb" />}
        <div className="threadMain">
          <a href={`#thread/${thread.id}`}><h3 className="threadTitle">{thread.title}</h3></a>
          {thread.description && <p className="threadDescription">{thread.description}</p>}
        </div>
        <div className="threadAside">
          <time className="threadTime">{thread.timestamp}</time>
          <ThreadMeta thread={thread} layout="board" />
        </div>
      </article>
    );
  }
  return (
    <article className={`threadCard ${layout}`}>
      {thread.image ? <Image className="thumb" asset={thread.image} /> : <div className="thumb" />}
      <div>
        <a href={`#thread/${thread.id}`}><h3 className="threadTitle">{thread.title}</h3></a>
        {thread.description && <p className="threadDescription">{thread.description}</p>}
        <ThreadMeta thread={thread} layout={layout} />
      </div>
      <time className="threadTime">{thread.timestamp}</time>
    </article>
  );
}
