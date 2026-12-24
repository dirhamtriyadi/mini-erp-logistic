"use client";
// Adapted from the official shadcn/ui sidebar-07 block (MIT).
import { NavMain, type NavigationItem } from "./nav-main";
import { ThemeToggle } from "@/components/theme-toggle";
import { usePathname } from "next/navigation";
import type { ReactNode } from "react";
import {
  GalleryVerticalEnd,
  LayoutDashboard,
  Package,
  UsersRound,
  ShieldCheck,
  ScrollText,
  KeyRound,
  LogOut,
  Trash2,
  ChevronsUpDown,
} from "lucide-react";
import { can, type Principal } from "@/lib/access";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from "@/components/ui/breadcrumb";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Separator } from "@/components/ui/separator";
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupLabel,
  SidebarHeader,
  SidebarInset,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarProvider,
  SidebarRail,
  SidebarTrigger,
  useSidebar,
} from "@/components/ui/sidebar";

const pages: Record<string, string> = {
  whatsapp: "WhatsApp",
  trash: "Sampah",
  monitor: "Monitoring",
  operations: "Operasional",
  vehicles: "Kendaraan & QR",
  registration: "Registrasi kendaraan",
  master: "Master data",
  items: "Barang",
  expeditions: "Ekspedisi",
  "vehicle-types": "Tipe mobil",
  users: "Users",
  roles: "Roles",
  audit: "Audit aktivitas",
  password: "Ganti password",
};
type Props = {
  user: Principal | null;
  tab: string;
  onNavigate: (tab: string) => void;
  onLogout: () => Promise<void>;
  loggingOut: boolean;
  children: ReactNode;
};
function AppSidebar({
  user,
  tab,
  onNavigate,
  onLogout,
  loggingOut,
}: Omit<Props, "children">) {
  const { isMobile, setOpenMobile } = useSidebar();
  const navigate = (page: string) => {
    onNavigate(page);
    if (isMobile) setOpenMobile(false);
  };
  const initials = (user?.name ?? "User")
    .trim()
    .split(/\s+/)
    .slice(0, 2)
    .map((part) => part[0])
    .join("")
    .toUpperCase();
  const roleNames =
    user?.roles.map((role) => role.name).join(", ") || "Akses langsung";
  const operations: NavigationItem[] = [
    { id: "monitor", label: "Monitoring", icon: LayoutDashboard },
    ...(can(user, "visits.read") || can(user, "visits.read.own")
      ? [{ id: "operations", label: "Operasional", icon: Package }]
      : []),
    ...([
      "vehicles.read",
      "vehicles.manage",
      "gate_in.create",
      "visits.read.own",
    ].some((key) => can(user, key))
      ? [{ id: "vehicles", label: "Kendaraan & QR", icon: Package }]
      : []),
    ...(can(user, "vehicles.manage") ||
    (can(user, "visits.create") && !!user?.phone)
      ? [{ id: "registration", label: "Registrasi kendaraan", icon: Package }]
      : []),
    ...(can(user, "items.manage") ||
    can(user, "expeditions.manage") ||
    can(user, "vehicle_types.manage")
      ? [
          {
            id: "master",
            label: "Master Data",
            icon: Package,
            children: [
              ...(can(user, "items.manage")
                ? [{ id: "items", label: "Barang", icon: Package }]
                : []),
              ...(can(user, "expeditions.manage")
                ? [{ id: "expeditions", label: "Ekspedisi", icon: Package }]
                : []),
              ...(can(user, "vehicle_types.manage")
                ? [{ id: "vehicle-types", label: "Tipe mobil", icon: Package }]
                : []),
            ],
          },
        ]
      : []),
  ];
  const administration: NavigationItem[] = [
    ...(can(user, "trash.read") &&
    [
      "access.manage",
      "items.manage",
      "expeditions.manage",
      "vehicle_types.manage",
      "vehicles.delete",
      "vehicles.restore",
      "vehicles.purge",
      "visits.delete",
      "visits.restore",
      "visits.purge",
    ].some((key) => can(user, key))
      ? [{ id: "trash", label: "Sampah", icon: Trash2 }]
      : []),
    ...(can(user, "whatsapp.manage")
      ? [{ id: "whatsapp", label: "WhatsApp", icon: ShieldCheck }]
      : []),
    ...(can(user, "access.manage")
      ? [
          { id: "users", label: "Users", icon: UsersRound },
          { id: "roles", label: "Roles", icon: ShieldCheck },
        ]
      : []),
    ...(can(user, "audit.read")
      ? [{ id: "audit", label: "Audit aktivitas", icon: ScrollText }]
      : []),
  ];
  return (
    <Sidebar collapsible="icon">
      <SidebarHeader>
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton
              size="lg"
              onClick={() => navigate("monitor")}
              tooltip="Mini ERP"
            >
              <div className="flex aspect-square size-8 items-center justify-center rounded-lg bg-sidebar-primary text-sidebar-primary-foreground">
                <GalleryVerticalEnd className="size-4" />
              </div>
              <div className="grid flex-1 text-left text-sm leading-tight">
                <span className="truncate font-semibold">Mini ERP</span>
                <span className="truncate text-xs text-muted-foreground">
                  Operasional logistik
                </span>
              </div>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarHeader>
      <SidebarContent>
        {[
          { label: "Operasional", items: operations },
          { label: "Administrasi", items: administration },
        ]
          .filter((group) => group.items.length)
          .map((group) => (
            <SidebarGroup key={group.label}>
              <SidebarGroupLabel>{group.label}</SidebarGroupLabel>
              <NavMain items={group.items} tab={tab} onNavigate={navigate} />
            </SidebarGroup>
          ))}
      </SidebarContent>
      <SidebarFooter>
        <SidebarMenu>
          <SidebarMenuItem>
            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <SidebarMenuButton
                  size="lg"
                  aria-label="Menu akun"
                  className="data-[state=open]:bg-sidebar-accent data-[state=open]:text-sidebar-accent-foreground"
                >
                  <Avatar className="size-8 rounded-lg">
                    <AvatarFallback className="rounded-lg">
                      {initials}
                    </AvatarFallback>
                  </Avatar>
                  <div className="grid flex-1 text-left text-sm leading-tight">
                    <span className="truncate font-medium">{user?.name}</span>
                    <span
                      className="truncate text-xs text-muted-foreground"
                      title={roleNames}
                    >
                      {roleNames}
                    </span>
                  </div>
                  <ChevronsUpDown className="ml-auto size-4" />
                </SidebarMenuButton>
              </DropdownMenuTrigger>
              <DropdownMenuContent
                className="min-w-56 rounded-lg"
                side={isMobile ? "top" : "right"}
                align="end"
                sideOffset={4}
              >
                <DropdownMenuLabel className="font-normal">
                  <p className="font-medium">{user?.name}</p>
                  <p className="max-w-64 truncate text-xs text-muted-foreground">
                    {roleNames}
                  </p>
                </DropdownMenuLabel>
                <DropdownMenuSeparator />
                <DropdownMenuGroup>
                  {!user?.driver_session_id && (
                    <DropdownMenuItem onSelect={() => navigate("password")}>
                      <KeyRound />
                      Ganti password
                    </DropdownMenuItem>
                  )}
                </DropdownMenuGroup>
                <DropdownMenuSeparator />
                <DropdownMenuItem
                  variant="destructive"
                  disabled={loggingOut}
                  onSelect={() => void onLogout()}
                >
                  <LogOut />
                  {loggingOut ? "Sedang keluar…" : "Keluar"}
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarFooter>
      <SidebarRail
        aria-label="Ciutkan atau perluas sidebar"
        title="Ciutkan atau perluas sidebar"
      />
    </Sidebar>
  );
}
export default function AdminShell({ children, ...props }: Props) {
  const pathname = usePathname();
  const action = pathname.endsWith("/edit")
    ? "Edit"
    : pathname.endsWith("/new")
      ? "Tambah"
      : null;
  return (
    <SidebarProvider>
      <a
        href="#main-content"
        className="sr-only z-50 rounded bg-background p-3 focus:not-sr-only focus:absolute"
      >
        Lewati navigasi
      </a>
      <AppSidebar {...props} />
      <SidebarInset className="min-w-0">
        <header className="sticky top-0 z-10 flex h-16 shrink-0 items-center justify-between gap-2 border-b bg-background/95 px-4 backdrop-blur-sm md:px-6">
          <div className="flex min-w-0 items-center gap-2">
            <SidebarTrigger
              className="-ml-1"
              aria-label="Buka atau tutup sidebar"
            />
            <Separator
              orientation="vertical"
              className="mr-2 data-[orientation=vertical]:h-4"
            />
            <Breadcrumb>
              <BreadcrumbList>
                <BreadcrumbItem className="hidden sm:block">
                  <BreadcrumbLink asChild>
                    <button onClick={() => props.onNavigate("monitor")}>
                      Mini ERP
                    </button>
                  </BreadcrumbLink>
                </BreadcrumbItem>
                <BreadcrumbSeparator className="hidden sm:block" />
                {["items", "expeditions", "vehicle-types"].includes(
                  props.tab,
                ) && (
                  <>
                    <BreadcrumbItem>
                      <BreadcrumbLink asChild>
                        <button onClick={() => props.onNavigate("master")}>
                          Master Data
                        </button>
                      </BreadcrumbLink>
                    </BreadcrumbItem>
                    <BreadcrumbSeparator />
                  </>
                )}
                <BreadcrumbItem>
                  <BreadcrumbPage>
                    {pages[props.tab] ?? "Monitoring"}
                    {action ? ` / ${action}` : ""}
                  </BreadcrumbPage>
                </BreadcrumbItem>
              </BreadcrumbList>
            </Breadcrumb>
          </div>
          <div className="flex items-center gap-3">
            <span className="hidden text-xs text-muted-foreground sm:inline">
              Waktu Indonesia Barat
            </span>
            <ThemeToggle />
          </div>
        </header>
        {children}
      </SidebarInset>
    </SidebarProvider>
  );
}
