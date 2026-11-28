import { boards, threads } from "../data/mockData";
import { Header } from "../components/shared/Header";
import { SectionHeading } from "../components/shared/SectionHeading";
import { BoardGrid } from "../components/boards/BoardGrid";
import { ThreadList } from "../components/threads/ThreadList";
import { Divider } from "../components/ui/Divider";

export function HomePage() {
  return <div className="shell"><div className="page page--home"><Header /><main>
    <section className="homeBoards"><SectionHeading>Boards</SectionHeading><BoardGrid boards={boards} columns={3} /></section>
    <Divider className="homeDivider" />
    <section className="homeThreads"><SectionHeading>Popular Threads</SectionHeading><ThreadList threads={threads.slice(0, 3)} layout="home" /></section>
  </main></div></div>;
}
