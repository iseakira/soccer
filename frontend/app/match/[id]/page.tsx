import { fetchMatch } from "@/lib/api";
import MatchViewer from "@/components/MatchViewer";

export default async function MatchPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  const story = await fetchMatch(Number(id));
  return <MatchViewer story={story} />;
}
