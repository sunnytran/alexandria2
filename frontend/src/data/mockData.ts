import type { Board } from "../types/board";
import type { ImageAsset, Thread } from "../types/thread";

const names = ["anime", "video games", "technology", "television", "music", "literature", "fitness", "politics", "paranormal"];
export const boards: Board[] = names.map((name) => ({ id: name.replace(/ /g, "-"), name }));

const referenceImage = (src: string, x: number, y: number, alt: string): ImageAsset => ({
  src,
  sourceWidth: 1448,
  sourceHeight: 1086,
  crop: { x, y },
  alt,
});
const frontImage = "/tests/references/frontpage.png";
const boardImage = "/tests/references/board.png";

export const threads: Thread[] = [
  { id: "stoicism", board: "lit", title: "Is Stoicism still relevant in the modern world?", replies: 142, images: 27, timestamp: "01/26/25 14:37", image: referenceImage(frontImage, 82, 664, "Marble statue") },
  { id: "best-anime", board: "a", title: "Best anime of the 2020s so far?", replies: 368, images: 92, timestamp: "01/26/25 12:03", image: referenceImage(frontImage, 82, 798, "Anime character") },
  { id: "keyboard-general", board: "g", title: "Mechanical keyboard general", replies: 587, images: 136, timestamp: "01/26/25 09:58", image: referenceImage(frontImage, 82, 935, "Mechanical keyboard") },
  { id: "essential-post-punk", board: "music", title: "Essential post-punk albums?", description: "What are the essential post-punk albums everyone should hear? I’m looking for both the well-known classics and some lesser-known gems. Particularly interested in albums that define the sound of the genre beyond just the big names ...", replies: 127, images: 24, timestamp: "03/14/26 16:02", image: referenceImage(boardImage, 70, 305, "Post-punk album art") },
  { id: "vinyl-pickups", board: "music", title: "New vinyl pickups", description: "Got these in the mail today. Thoughts? Picked up a few records I’ve been hunting for, including a first pressing of In the Aeroplane Over the Sea and a reissue of Homogenic. Curious what everyone thinks, and if there are any other pressings I should look out for ...", replies: 43, images: 12, timestamp: "03/14/26 15:48", image: referenceImage(boardImage, 70, 455, "Vinyl record") },
  { id: "rate-my-taste", board: "music", title: "Rate my taste", description: "Been listening to a lot of this lately. Am I based or not? Here’s my current rotation: Radiohead, My Bloody Valentine, Death Grips, Fiona Apple, and Godspeed You! Black Emperor. Open to recs and brutally honest opinions ...", replies: 209, images: 37, timestamp: "03/14/26 15:21", image: referenceImage(boardImage, 70, 606, "Musician") },
  { id: "music-studying", board: "music", title: "Best music for studying?", description: "Looking for recommendations. Preferably not too distracting. I usually study for long periods, so something atmospheric or consistent is ideal. Could be any genre as long as it helps with focus ...", replies: 39, images: 3, timestamp: "03/14/26 14:58", image: referenceImage(boardImage, 70, 756, "Person wearing headphones") },
  { id: "ambient-general", board: "music", title: "Ambient general", description: "Discuss ambient, drone, and related genres. Share your favorite artists, albums, and hidden gems. Also interested in newer releases and lesser-known labels ...", replies: 73, images: 19, timestamp: "03/14/26 14:41", image: referenceImage(boardImage, 70, 900, "Mountain landscape") },
];
