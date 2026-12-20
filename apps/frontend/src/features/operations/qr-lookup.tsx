"use client";
import { useEffect, useId, useRef, useState } from "react";
import { useRouter } from "next/navigation";
import { z } from "zod";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardHeader, CardTitle, CardContent } from "@/components/ui/card";
import { FormError } from "@/features/access/form-parts";
function qrPath(raw: string) {
  const input = raw.trim();
  const payload = input.startsWith("{") ? JSON.parse(input) : { id: input };
  const vehicle = typeof payload.vehicle_id === "string";
  const id = z
    .string()
    .uuid()
    .parse(vehicle ? payload.vehicle_id : payload.id);
  return `/admin/${vehicle ? "vehicles" : "operations"}/${id}`;
}
export default function QRLookup() {
  const router = useRouter();
  const [raw, setRaw] = useState("");
  const [error, setError] = useState("");
  const [camera, setCamera] = useState(false);
  const [file, setFile] = useState<File | null>(null);
  function open(value: string) {
    try {
      router.push(qrPath(value));
      setCamera(false);
      setFile(null);
      setError("");
    } catch {
      setError("QR/ID tidak valid. Gunakan QR kendaraan Mini ERP.");
      setCamera(false);
      setFile(null);
    }
  }
  return (
    <Card>
      <CardHeader>
        <CardTitle>Buka kendaraan dari QR</CardTitle>
      </CardHeader>
      <CardContent className="space-y-4">
        <FormError message={error} />
        <div className="flex flex-wrap gap-3">
          <Button
            type="button"
            variant="outline"
            onClick={() => {
              setFile(null);
              setCamera((v) => !v);
              setError("");
            }}
          >
            {camera ? "Tutup kamera" : "Scan dengan kamera"}
          </Button>
          <label className="text-sm">
            Atau pilih gambar QR
            <Input
              type="file"
              accept="image/*"
              disabled={camera}
              onChange={(e) => {
                const next = e.target.files?.[0];
                if (next) {
                  setError("");
                  setFile(next);
                }
                e.target.value = "";
              }}
            />
          </label>
        </div>
        {(camera || file) && (
          <Reader
            camera={camera}
            file={file}
            found={open}
            failed={(message) => {
              setError(message);
              setCamera(false);
              setFile(null);
            }}
          />
        )}
        <form
          className="flex flex-wrap gap-2"
          onSubmit={(e) => {
            e.preventDefault();
            open(raw);
          }}
        >
          <Input
            className="min-w-48 flex-1"
            aria-label="Isi QR atau ID kunjungan"
            placeholder="Tempel isi QR / ID kunjungan"
            value={raw}
            onChange={(e) => setRaw(e.target.value)}
          />
          <Button disabled={!raw.trim()}>Buka</Button>
        </form>
        <p className="text-sm text-muted-foreground">
          Kamera membutuhkan HTTPS atau localhost dan izin browser. Jika memakai
          HTTP melalui IP LAN, pilih gambar QR atau cari nomor polisi pada
          tabel.
        </p>
      </CardContent>
    </Card>
  );
}
function Reader({
  camera,
  file,
  found,
  failed,
}: {
  camera: boolean;
  file: File | null;
  found: (value: string) => void;
  failed: (error: string) => void;
}) {
  const id = `qr-${useId().replaceAll(":", "")}`;
  const callbacks = useRef({ found, failed });
  useEffect(() => {
    callbacks.current = { found, failed };
  }, [found, failed]);
  const chain = useRef<Promise<void>>(Promise.resolve());
  useEffect(() => {
    let cancelled = false;
    let completed = false;
    let scanner: import("html5-qrcode").Html5Qrcode | undefined;
    const task = chain.current
      .catch(() => {})
      .then(async () => {
        const { Html5Qrcode, Html5QrcodeSupportedFormats } =
          await import("html5-qrcode");
        if (cancelled) return;
        scanner = new Html5Qrcode(id, {
          formatsToSupport: [Html5QrcodeSupportedFormats.QR_CODE],
          verbose: false,
        });
        const success = (value: string) => {
          if (!cancelled && !completed) {
            completed = true;
            callbacks.current.found(value);
          }
        };
        try {
          if (camera) {
            if (!window.isSecureContext)
              throw new Error("Kamera memerlukan HTTPS atau localhost.");
            await scanner.start(
              { facingMode: "environment" },
              { fps: 10, qrbox: { width: 220, height: 220 } },
              success,
              () => {},
            );
          } else if (file) {
            if (file.size > 10 * 1024 * 1024)
              throw new Error("Ukuran gambar maksimal 10 MB.");
            success(await scanner.scanFile(file, true));
          }
        } catch {
          if (!cancelled)
            callbacks.current.failed(
              "QR belum terbaca atau kamera tidak tersedia. Periksa izin/HTTPS, pilih gambar yang jelas, atau gunakan pencarian nopol.",
            );
        }
      });
    void task.catch(() => {
      if (!cancelled)
        callbacks.current.failed(
          "Scanner gagal dimuat. Coba lagi atau cari nopol.",
        );
    });
    chain.current = task;
    return () => {
      cancelled = true;
      chain.current = task
        .catch(() => {})
        .then(async () => {
          if (scanner?.isScanning) await scanner.stop();
          scanner?.clear();
        })
        .catch(() => {});
    };
  }, [camera, file, id]);
  return (
    <div
      id={id}
      className="mx-auto w-full max-w-sm overflow-hidden rounded border bg-white text-black"
    />
  );
}
