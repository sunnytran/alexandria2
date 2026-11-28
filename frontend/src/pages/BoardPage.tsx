import { useState } from "react";
import { threads } from "../data/mockData";
import { Header } from "../components/shared/Header";
import { ThreadList } from "../components/threads/ThreadList";
import { Tabs } from "../components/ui/Tabs";
import { PostComposer } from "../components/composer/PostComposer";

export function BoardPage({ board = "music" }: { board?: string }) {
  const [tab, setTab] = useState("all threads");
  const [composerOpen, setComposerOpen] = useState(true);
  const boardThreads = threads.filter((thread) => thread.board === board);
  const visible = tab === "popular" ? [...boardThreads].sort((a, b) => b.replies - a.replies) : tab === "recent" ? [...boardThreads].reverse() : boardThreads;
  return <div className="shell"><div className="page page--board"><Header /><main>
    <section className="boardIntro"><h1>/{board}</h1></section>
    <section className="boardContent"><Tabs active={tab} onChange={setTab} /><ThreadList threads={visible} layout="board" /></section>
    <PostComposer open={composerOpen} onClose={() => setComposerOpen(false)} />
  </main></div></div>;
}
