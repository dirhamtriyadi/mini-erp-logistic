"use client";
import type { WeightComparison } from "@/lib/api";
import { Card, CardHeader, CardTitle, CardContent } from "@/components/ui/card";
const kg = (n: number) =>
  n.toLocaleString("id-ID", { maximumFractionDigits: 3 }) + " kg";
export function weightDifferenceText(d: number) {
  return d === 0
    ? "Sesuai · selisih 0 kg"
    : `${d > 0 ? "Lebih" : "Kurang"} ${kg(Math.abs(d))} (${d > 0 ? "+" : "−"}${kg(Math.abs(d))})`;
}
export default function WeightComparisonPanel({
  comparison: c,
}: {
  comparison?: WeightComparison;
}) {
  if (!c) return null;
  return (
    <Card
      className={
        c.status === "over" || c.status === "under" ? "border-amber-500" : ""
      }
    >
      <CardHeader>
        <CardTitle>Perbandingan netto</CardTitle>
      </CardHeader>
      <CardContent className="space-y-3">
        {c.status === "cancelled" ? (
          <p>Tidak dibandingkan: transaksi dibatalkan.</p>
        ) : (
          <>
            <dl className="grid gap-3 sm:grid-cols-2">
              <div>
                <dt>Netto seharusnya</dt>
                <dd className="font-semibold">
                  {c.expected_net_weight == null
                    ? "Belum dapat dihitung"
                    : kg(c.expected_net_weight)}
                </dd>
              </div>
              <div>
                <dt>Netto timbang</dt>
                <dd className="font-semibold">
                  {c.status === "missing_empty"
                    ? "Berat kosong belum ada"
                    : c.actual_net_weight == null
                      ? "Belum ditimbang"
                      : kg(c.actual_net_weight)}
                </dd>
              </div>
            </dl>
            {c.difference != null && (
              <p className="text-lg font-semibold" role="status">
                {weightDifferenceText(c.difference)}
              </p>
            )}
            {c.status === "missing_reference" && (
              <p className="text-amber-700 dark:text-amber-400">
                Acuan belum lengkap: {c.missing_reference_count} muatan belum
                memiliki berat per satuan. Selisih belum dapat ditentukan.
              </p>
            )}
            {c.status === "no_loads" && <p>Belum ada muatan.</p>}
            {c.status === "missing_empty" && (
              <p className="text-amber-700 dark:text-amber-400">
                Timbang kosong tidak dicatat, sehingga netto dan selisih tidak
                dapat dihitung.
              </p>
            )}
            <p className="text-sm text-muted-foreground">
              Netto seharusnya = total qty × berat acuan per satuan. Selisih =
              netto timbang − netto seharusnya. Acuan mengikuti berat saat
              muatan ditambahkan.
            </p>
          </>
        )}
      </CardContent>
    </Card>
  );
}
