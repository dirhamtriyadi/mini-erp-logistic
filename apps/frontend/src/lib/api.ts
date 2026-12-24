export type PageMeta = {
  page: number;
  per_page: number;
  total: number;
  total_pages: number;
  from: number;
  to: number;
  has_next: boolean;
  has_previous: boolean;
  sort_by: string;
  order: "asc" | "desc";
};
export type PageResult<T> = {
  data: T[];
  meta: PageMeta;
  links: {
    first: string;
    last: string;
    next: string | null;
    previous: string | null;
  };
};
export class ApiError extends Error {
  constructor(
    message: string,
    public status: number,
    public details: Record<string, string[]> = {},
  ) {
    super(message);
  }
}
async function request(
  path: string,
  body?: unknown,
  method = body ? "POST" : "GET",
) {
  const response = await fetch(`/api/v1${path}`, {
    method,
    headers: body ? { "Content-Type": "application/json" } : undefined,
    body: body ? JSON.stringify(body) : undefined,
    cache: "no-store",
  });
  if (response.status === 204) return undefined;
  const result = await response
    .json()
    .catch(() => ({ message: "Respons server tidak valid" }));
  if (!response.ok)
    throw new ApiError(
      result.message ?? `HTTP ${response.status}`,
      response.status,
      result.error?.details,
    );
  return result;
}
export async function api<T>(
  path: string,
  body?: unknown,
  method = body ? "POST" : "GET",
): Promise<T> {
  return (await request(path, body, method))?.data as T;
}
export async function apiPage<T>(path: string): Promise<PageResult<T>> {
  return (await request(path)) as PageResult<T>;
}
// Dropdowns fetch every page; no silent truncation when a catalog exceeds one page.
export async function apiAll<T>(path: string): Promise<T[]> {
  const items: T[] = [];
  const seen = new Set<number | string>();
  const [base, query] = path.split("?");
  const params = new URLSearchParams(query);
  params.set("per_page", "100");
  if (!params.has("sort_by")) params.set("sort_by", "id");
  if (!params.has("order")) params.set("order", "asc");
  for (let page = 1; page <= 1000000; page++) {
    params.set("page", String(page));
    const result = await apiPage<T>(`${base}?${params}`);
    if (
      result.meta.page !== page ||
      (result.meta.has_next && result.data.length === 0)
    ) {
      throw new Error(
        "Daftar pilihan belum lengkap. Muat ulang halaman untuk mencoba lagi.",
      );
    }
    for (const item of result.data) {
      const id = (item as { id?: number | string }).id;
      if (id === undefined || !seen.has(id)) items.push(item);
      if (id !== undefined) seen.add(id);
    }
    if (!result.meta.has_next) return items;
  }
  throw new Error("Daftar pilihan terlalu besar untuk dimuat.");
}
export type WeightComparison = {
  expected_net_weight: number | null;
  actual_net_weight: number | null;
  difference: number | null;
  status:
    | "no_loads"
    | "missing_reference"
    | "not_weighed"
    | "missing_empty"
    | "equal"
    | "over"
    | "under"
    | "cancelled";
  missing_reference_count: number;
};
export type VehicleType = { id: number; name: string; active: boolean };
export type Weighing = {
  id: number;
  visit_id: string;
  user_id: number;
  created_at: string;
  empty_weight: number | null;
  loaded_weight: number | null;
  net_weight: number | null;
  empty_weighed_by: number | null;
  empty_weighed_at: string | null;
  loaded_weighed_by: number | null;
  loaded_weighed_at: string | null;
};
export function weightText(value?: number | null) {
  return value == null ? "—" : `${value} kg`;
}
export type Visit = {
  vehicle_type_id?: number | null;
  vehicle_type_name_at_load?: string;
  vehicle_type?: VehicleType | null;
  weight_comparison?: WeightComparison;
  driver_session_id?: string;
  id: string;
  queue_number: string;
  driver_name: string;
  phone: string;
  vehicle: { plate: string; qr_code?: string };
  outcome?: string;
  gate_entry?: { user_name: string; created_at: string };
  cancellation?: Cancellation;
  cancellation_weighing_required?: boolean;
  expedition: { id: number; name: string };
  status: string;
  created_at: string;
  loads?: {
    id: number;
    qty: number;
    unit: string;
    unit_weight_kg?: number | null;
    item: { id: number; name: string };
  }[];
  weighing?: Weighing | null;
  gate_out?: { user_id: number; user_name: string; created_at: string };
};
export const statuses: Record<string, string> = {
  registered: "Registrasi",
  queued: "Antri muat",
  loading: "Proses muat",
  loaded: "Menunggu timbang",
  weighed: "Selesai timbang",
  waiting_exit: "Parkir · urus surat jalan",
  exited: "Keluar",
  cancel_requested: "Pengajuan batal muat",
  cancelled_waiting_exit: "Batal · menunggu keluar",
};

export type VehicleIdentity = {
  id: number;
  qr_code: string;
  plate: string;
  driver_name: string;
  phone: string;
  expedition_id: number | null;
  expedition?: { id: number; name: string };
  created_at: string;
};
export type VehicleLookup = {
  vehicle: VehicleIdentity;
  active_visit: Pick<Visit, "id" | "queue_number" | "status"> | null;
  last_visit_id: string;
};
export type Cancellation = {
  cancelled_at?: string;
  canceller_name: string;
  reason: string;
  requester_name: string;
  created_at: string;
  empty_confirmed_at?: string;
  empty_confirmer_name: string;
  empty_note: string;
  approved_at?: string;
  approver_name: string;
  approval_note: string;
  waive_weighing: boolean;
  weighed_at?: string;
  empty_weight?: number;
  weigher_name: string;
  returns?: { load_id: number; qty: number }[];
};
export function vehicleQR(vehicle: { qr_code?: string }, legacyId: string) {
  return JSON.stringify(
    vehicle.qr_code ? { vehicle_id: vehicle.qr_code } : { id: legacyId },
  );
}
export function canExit(visit: Visit) {
  if (visit.status === "cancelled_waiting_exit") {
    const c = visit.cancellation;
    return !!(c?.cancelled_at && c.empty_confirmed_at);
  }
  return (
    ["waiting_exit", "weighed"].includes(visit.status) &&
    visit.weighing?.loaded_weight != null &&
    !!visit.loads?.length
  );
}
