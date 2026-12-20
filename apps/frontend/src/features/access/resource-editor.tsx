"use client";
import { useEffect, useState, type ReactNode } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";
import { api } from "@/lib/api";
import { Button } from "@/components/ui/button";
import { Card, CardHeader, CardTitle, CardContent } from "@/components/ui/card";
import { FormError } from "./form-parts";
export default function ResourceEditor<T>({
  resource,
  readEndpoint,
  label,
  id,
  editor,
  onChange,
}: {
  resource: string;
  readEndpoint?: string;
  label: string;
  id: string | null;
  editor: (row: T | null, saved: () => void) => ReactNode;
  onChange: () => void;
}) {
  const router = useRouter();
  const [state, setState] = useState<{
    row: T | null;
    loading: boolean;
    error: string;
  }>({ row: null, loading: !!id, error: "" });
  useEffect(() => {
    if (!id) return;
    let live = true;
    api<T>(`${readEndpoint ?? `/admin/${resource}`}/${id}`)
      .then((row) => {
        if (live) setState({ row, loading: false, error: "" });
      })
      .catch((e) => {
        if (live) setState({ row: null, loading: false, error: e.message });
      });
    return () => {
      live = false;
    };
  }, [resource, readEndpoint, id]);
  return (
    <div className="space-y-4">
      <Button asChild variant="outline">
        <Link href={`/admin/${resource}`}>Kembali ke daftar</Link>
      </Button>
      <Card>
        <CardHeader>
          <CardTitle>
            {id ? "Edit" : "Tambah"} {label}
          </CardTitle>
        </CardHeader>
        <CardContent>
          {state.loading ? (
            <p role="status">Memuat data…</p>
          ) : state.error ? (
            <FormError message={state.error} />
          ) : (
            editor(state.row, () => {
              onChange();
              router.push(`/admin/${resource}`);
            })
          )}
        </CardContent>
      </Card>
    </div>
  );
}
