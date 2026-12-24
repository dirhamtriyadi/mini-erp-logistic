"use client";
import Link from "next/link";
import { Package, Truck, Car, ArrowUpRight } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
const entries = [
  {
    key: "items",
    title: "Barang",
    description:
      "Kelola kode barang, satuan, berat per satuan, dan status ketersediaan untuk proses muat.",
    icon: Package,
  },
  {
    key: "expeditions",
    title: "Ekspedisi",
    description:
      "Kelola perusahaan angkutan, alamat, dan kontak yang digunakan saat registrasi kendaraan.",
    icon: Truck,
  },
  {
    key: "vehicle-types",
    title: "Tipe mobil",
    description:
      "Kelola daftar tipe mobil yang dipilih gudang pada proses muat.",
    icon: Car,
  },
];
export default function MasterData({ permissions }: { permissions: string[] }) {
  const allowed = entries.filter((e) =>
    permissions.includes(`${e.key.replace("-", "_")}.manage`),
  );
  if (!allowed.length) return <p>Akses Master Data tidak tersedia.</p>;
  return (
    <div className="grid gap-4 md:grid-cols-2">
      {allowed.map((entry) => (
        <Card key={entry.key}>
          <CardHeader>
            <div className="mb-3 flex size-11 items-center justify-center rounded-xl bg-primary/10 text-primary">
              <entry.icon className="size-5" />
            </div>
            <CardTitle>{entry.title}</CardTitle>
          </CardHeader>
          <CardContent className="space-y-5">
            <p className="text-sm text-muted-foreground">{entry.description}</p>
            <Button asChild variant="outline">
              <Link href={`/admin/${entry.key}`}>
                Kelola {entry.title}
                <ArrowUpRight className="size-4" />
              </Link>
            </Button>
          </CardContent>
        </Card>
      ))}
    </div>
  );
}
