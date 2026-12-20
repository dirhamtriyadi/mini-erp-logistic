"use client";

import { ChartNoAxesCombined, Scale } from "lucide-react";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { statuses } from "@/lib/api";

export type OperationalMetrics = {
  status_distribution: { status: string; total: number }[];
  expedition_tonnage: {
    expedition_id: number;
    expedition_name: string;
    net_weight: number;
    vehicles: number;
  }[];
};

const number = new Intl.NumberFormat("id-ID", { maximumFractionDigits: 3 });
const colors: Record<string, string> = {
  registered: "bg-slate-400 dark:bg-slate-500",
  queued: "bg-amber-500 dark:bg-amber-400",
  loading: "bg-blue-500 dark:bg-blue-400",
  loaded: "bg-cyan-500 dark:bg-cyan-400",
  weighed: "bg-violet-500 dark:bg-violet-400",
  waiting_exit: "bg-indigo-500 dark:bg-indigo-400",
  cancel_requested: "bg-orange-500 dark:bg-orange-400",
  cancelled_waiting_exit: "bg-rose-500 dark:bg-rose-400",
  exited: "bg-emerald-500 dark:bg-emerald-400",
};

export default function OperationalCharts({
  data,
}: {
  data: OperationalMetrics;
}) {
  const distribution = data.status_distribution ?? [];
  const expeditions = data.expedition_tonnage ?? [];
  const total = distribution.reduce((sum, row) => sum + row.total, 0);
  const maxStatus = Math.max(1, ...distribution.map((row) => row.total));
  const maxWeight = Math.max(1, ...expeditions.map((row) => row.net_weight));
  const totalWeight = expeditions.reduce((sum, row) => sum + row.net_weight, 0);
  return (
    <div className="grid min-w-0 gap-4 xl:grid-cols-2">
      <Card className="min-w-0">
        <CardHeader>
          <div className="flex flex-wrap items-center justify-between gap-2">
            <CardTitle className="flex items-center gap-2">
              <ChartNoAxesCombined className="size-4 text-primary" />
              Distribusi status
            </CardTitle>
            <Badge variant="secondary">{number.format(total)} kendaraan</Badge>
          </div>
          <p className="text-sm text-muted-foreground">
            Status terkini kendaraan yang terdaftar hari ini · WIB
          </p>
        </CardHeader>
        <CardContent>
          {total === 0 && (
            <p className="mb-4 rounded-lg bg-muted/50 p-3 text-sm text-muted-foreground">
              Belum ada kendaraan yang terdaftar hari ini.
            </p>
          )}
          <ul
            className="space-y-4"
            aria-label="Distribusi status kendaraan hari ini"
          >
            {distribution.map((row) => (
              <li key={row.status}>
                <div className="mb-1.5 flex items-center justify-between gap-3 text-sm">
                  <span>{statuses[row.status] ?? row.status}</span>
                  <span className="font-medium tabular-nums">
                    {number.format(row.total)}{" "}
                    <span className="font-normal text-muted-foreground">
                      kendaraan
                    </span>
                  </span>
                </div>
                <div
                  className="h-2 overflow-hidden rounded-full bg-muted"
                  aria-hidden="true"
                >
                  <div
                    className={`h-full rounded-full motion-safe:transition-[width] motion-safe:duration-500 ${colors[row.status] ?? "bg-primary"}`}
                    style={{ width: `${(row.total / maxStatus) * 100}%` }}
                  />
                </div>
              </li>
            ))}
          </ul>
        </CardContent>
      </Card>
      <Card className="min-w-0">
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Scale className="size-4 text-primary" />
            Netto per ekspedisi
          </CardTitle>
          <p className="text-sm text-muted-foreground">
            Hasil penimbangan hari ini · WIB · termasuk kendaraan yang terdaftar
            sebelumnya
          </p>
        </CardHeader>
        <CardContent>
          <div className="mb-5 rounded-xl border bg-muted/30 p-4">
            <p className="text-xs font-medium uppercase tracking-wider text-muted-foreground">
              Total netto
            </p>
            <p className="mt-1 text-3xl font-semibold tracking-tight tabular-nums">
              {number.format(totalWeight)}{" "}
              <span className="text-base font-normal text-muted-foreground">
                kg
              </span>
            </p>
            <p className="mt-1 text-xs text-muted-foreground">
              {number.format(totalWeight / 1000)} ton · {expeditions.length}{" "}
              ekspedisi
            </p>
          </div>
          {expeditions.length === 0 ? (
            <p className="py-8 text-center text-sm text-muted-foreground">
              Belum ada penimbangan hari ini.
            </p>
          ) : (
            <div
              className="max-h-80 overflow-y-auto rounded-md pr-2 focus-visible:outline-2 focus-visible:outline-ring"
              tabIndex={0}
              role="region"
              aria-label="Netto seluruh ekspedisi, gulir untuk melihat lainnya"
            >
              <ol className="space-y-5">
                {expeditions.map((row, index) => (
                  <li key={row.expedition_id}>
                    <div className="mb-2 flex items-start justify-between gap-3 text-sm">
                      <div className="flex min-w-0 gap-2">
                        <span className="text-muted-foreground tabular-nums">
                          {index + 1}.
                        </span>
                        <div className="min-w-0">
                          <p className="break-words font-medium">
                            {row.expedition_name}
                          </p>
                          <p className="text-xs text-muted-foreground">
                            {number.format(row.vehicles)} kendaraan
                          </p>
                        </div>
                      </div>
                      <span className="shrink-0 font-medium tabular-nums">
                        {number.format(row.net_weight)} kg
                      </span>
                    </div>
                    <div
                      className="h-2 overflow-hidden rounded-full bg-muted"
                      aria-hidden="true"
                    >
                      <div
                        className="h-full rounded-full bg-primary motion-safe:transition-[width] motion-safe:duration-500"
                        style={{
                          width: `${(row.net_weight / maxWeight) * 100}%`,
                        }}
                      />
                    </div>
                  </li>
                ))}
              </ol>
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
