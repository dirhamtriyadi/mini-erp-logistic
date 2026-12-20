"use client";
import { useCallback, useEffect, useRef, useState } from "react";
import { QRCodeSVG } from "qrcode.react";
import { api, ApiError } from "@/lib/api";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Card, CardHeader, CardTitle, CardContent } from "@/components/ui/card";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { FormError } from "@/features/access/form-parts";
import {
  AlertDialog,
  AlertDialogContent,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogCancel,
} from "@/components/ui/alert-dialog";

type Status = {
  provider: string;
  state: string;
  connected: boolean;
  paired: boolean;
  phone?: string;
  qr?: string;
  qr_expires_at?: string;
  message: string;
};
const labels: Record<string, string> = {
  disabled: "Simulasi",
  unpaired: "Belum dipasangkan",
  connecting: "Menghubungkan",
  pairing: "Menunggu scan QR",
  connected: "Terhubung",
  disconnected: "Terputus",
  stopped: "Layanan berhenti",
};
export default function WhatsAppConnection() {
  const [status, setStatus] = useState<Status | null>(null);
  const [error, setError] = useState("");
  const [actionError, setActionError] = useState("");
  const [busy, setBusy] = useState(false);
  const [confirm, setConfirm] = useState(false);
  const [denied, setDenied] = useState(false);
  const mutation = useRef(false);
  const version = useRef(0);
  const refresh = useCallback(async () => {
    if (mutation.current) return;
    const current = ++version.current;
    try {
      const result = await api<Status>("/admin/whatsapp");
      if (current === version.current) {
        setStatus(result);
        setError("");
        setDenied(false);
      }
    } catch (e) {
      if (current === version.current) {
        setError((e as Error).message);
        setStatus(null);
        if (e instanceof ApiError && [401, 403].includes(e.status))
          setDenied(true);
      }
    }
  }, []);
  useEffect(() => {
    if (denied) return;
    const initial = setTimeout(() => void refresh(), 0);
    const poll = setInterval(() => {
      if (document.visibilityState === "visible") void refresh();
    }, 3000);
    return () => {
      clearTimeout(initial);
      clearInterval(poll);
    };
  }, [refresh, denied]);
  async function action(name: "connect" | "logout") {
    if (mutation.current) return;
    mutation.current = true;
    version.current++;
    setBusy(true);
    setActionError("");
    try {
      if (name === "connect")
        setStatus(await api<Status>("/admin/whatsapp/connect", {}));
      else {
        await api("/admin/whatsapp/logout", {});
        setStatus(null);
        setConfirm(false);
      }
    } catch (e) {
      setActionError((e as Error).message);
    } finally {
      mutation.current = false;
      setBusy(false);
    }
  }
  return (
    <div className="max-w-3xl space-y-5">
      <FormError message={actionError || error} />
      <Card>
        <CardHeader>
          <CardTitle>WhatsApp pengirim OTP</CardTitle>
          <p className="text-sm text-muted-foreground">
            Satu nomor pengirim untuk login driver di web dan Android. Hanya
            pengguna dengan akses pengelolaan WhatsApp yang dapat melihat QR
            pairing.
          </p>
        </CardHeader>
        <CardContent className="space-y-5">
          {status ? (
            <>
              <div className="flex flex-wrap items-center gap-3">
                <Badge variant={status.connected ? "default" : "secondary"}>
                  {labels[status.state] ?? status.state}
                </Badge>
                <span>{status.phone || "Nomor belum dipasangkan"}</span>
              </div>
              <p role="status">{status.message}</p>
              {status.qr && !status.connected && (
                <div className="space-y-3">
                  <div className="w-fit max-w-full rounded bg-white p-3">
                    <QRCodeSVG
                      value={status.qr}
                      size={256}
                      marginSize={4}
                      title="QR pairing WhatsApp pengirim"
                      style={{ maxWidth: "100%", height: "auto" }}
                    />
                  </div>
                  <p className="text-sm text-muted-foreground">
                    QR diperbarui otomatis.{" "}
                    {status.qr_expires_at &&
                      `Berlaku sampai ${new Date(status.qr_expires_at).toLocaleTimeString("id-ID", { timeZone: "Asia/Jakarta" })} WIB.`}
                  </p>
                </div>
              )}
              {status.provider === "whatsmeow" && (
                <div className="flex flex-wrap gap-3">
                  <Button
                    disabled={
                      busy ||
                      status.connected ||
                      ["connecting", "pairing", "stopped"].includes(
                        status.state,
                      )
                    }
                    onClick={() => void action("connect")}
                  >
                    {status.paired
                      ? "Hubungkan kembali"
                      : "Hubungkan / buat QR"}
                  </Button>
                  <Button
                    variant="outline"
                    disabled={busy}
                    onClick={() => void refresh()}
                  >
                    Perbarui status
                  </Button>
                  {(status.paired || status.state === "pairing") && (
                    <Button
                      variant="destructive"
                      disabled={busy || (status.paired && !status.connected)}
                      onClick={() => setConfirm(true)}
                    >
                      {status.paired
                        ? "Lepas sesi WhatsApp"
                        : "Batalkan pairing"}
                    </Button>
                  )}
                </div>
              )}
              {status.paired && !status.connected && (
                <p className="text-sm text-muted-foreground">
                  Hubungkan kembali sebelum melepas sesi. Jika perangkat sudah
                  dicabut dari HP, tunggu pembaruan status lalu lakukan pairing
                  ulang.
                </p>
              )}
            </>
          ) : (
            <div className="space-y-3">
              <p>{error ? "Status tidak tersedia." : "Memuat status…"}</p>
              <Button
                variant="outline"
                disabled={busy}
                onClick={() => void refresh()}
              >
                Coba lagi
              </Button>
            </div>
          )}
        </CardContent>
      </Card>
      <Card>
        <CardHeader>
          <CardTitle>Cara menghubungkan</CardTitle>
        </CardHeader>
        <CardContent>
          <ol className="list-decimal space-y-2 pl-5">
            <li>Gunakan nomor WhatsApp khusus operasional.</li>
            <li>Klik Hubungkan / buat QR pada halaman ini.</li>
            <li>
              Di HP pengirim, buka WhatsApp → Perangkat tertaut → Tautkan
              perangkat, lalu pindai QR.
            </li>
            <li>
              Tunggu status Terhubung. OTP driver selanjutnya dikirim dari nomor
              tersebut.
            </li>
          </ol>
          <p className="mt-4 text-sm text-muted-foreground">
            Pairing tidak mengirim pesan percobaan. Restart backend memakai sesi
            tersimpan, selama sesi belum dicabut dari WhatsApp. Jangan
            membagikan QR pairing.
          </p>
        </CardContent>
      </Card>
      <Alert>
        <AlertDescription>
          Whatsmeow adalah integrasi unofficial. Koneksi dapat terputus atau
          nomor dibatasi. Ketika tidak terhubung, login OTP akan menampilkan
          kegagalan pengiriman; kode OTP tidak ditampilkan sebagai fallback.
        </AlertDescription>
      </Alert>
      <AlertDialog
        open={confirm}
        onOpenChange={(open) => {
          if (!busy) setConfirm(open);
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Lepas koneksi WhatsApp?</AlertDialogTitle>
            <AlertDialogDescription>
              Pengiriman OTP berhenti sampai nomor dipasangkan kembali. Login
              username/password petugas tetap tersedia.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <FormError message={actionError} />
          <AlertDialogFooter>
            <AlertDialogCancel disabled={busy}>Batal</AlertDialogCancel>
            <Button
              variant="destructive"
              disabled={busy}
              onClick={() => void action("logout")}
            >
              Ya, lepas sesi
            </Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
