import { notFound } from "next/navigation";
import DashboardScreen from "@/features/dashboard/dashboard-screen";
export default async function AdminPage({
  params,
}: {
  params: Promise<{ segments: string[] }>;
}) {
  const { segments } = await params;
  const [section, id, action] = segments;
  const list =
    segments.length === 1 &&
    [
      "whatsapp",
      "trash",
      "operations",
      "registration",
      "vehicles",
      "users",
      "roles",
      "master",
      "items",
      "expeditions",
      "vehicle-types",
      "audit",
      "password",
    ].includes(section);
  const resource = [
    "users",
    "roles",
    "items",
    "expeditions",
    "vehicle-types",
  ].includes(section);
  const create = resource && segments.length === 2 && id === "new";
  const edit =
    resource &&
    segments.length === 3 &&
    /^[1-9]\d*$/.test(id) &&
    action === "edit";
  const operation =
    ["operations", "vehicles"].includes(section) &&
    (segments.length === 2 || (segments.length === 3 && action === "edit")) &&
    /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(id);
  if (!list && !create && !edit && !operation) notFound();
  return <DashboardScreen />;
}
