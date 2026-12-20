"use client";

import { useState } from "react";
import { usePathname } from "next/navigation";
import { ChevronRight, type LucideIcon } from "lucide-react";
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from "@/components/ui/collapsible";
import {
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarMenuSub,
  SidebarMenuSubButton,
  SidebarMenuSubItem,
  useSidebar,
} from "@/components/ui/sidebar";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuTrigger,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuItem,
} from "@/components/ui/dropdown-menu";

export type NavigationItem = {
  id: string;
  label: string;
  icon: LucideIcon;
  children?: NavigationItem[];
};
type ItemProps = {
  item: NavigationItem;
  tab: string;
  onNavigate: (tab: string) => void;
};

function NavItem({ item, tab, onNavigate }: ItemProps) {
  const pathname = usePathname();
  const { state, isMobile } = useSidebar();
  const active =
    tab === item.id || !!item.children?.some((child) => child.id === tab);
  // A new route reveals its active group; manual toggles remain stable during polling.
  const [expanded, setExpanded] = useState<{
    path: string;
    open: boolean;
  } | null>(null);
  const open = expanded?.path === pathname ? expanded.open : active;
  const children = item.children ?? [];
  if (!children.length)
    return (
      <SidebarMenuItem>
        <SidebarMenuButton
          type="button"
          isActive={active}
          aria-current={tab === item.id ? "page" : undefined}
          onClick={() => onNavigate(item.id)}
          tooltip={item.label}
        >
          <item.icon />
          <span>{item.label}</span>
        </SidebarMenuButton>
      </SidebarMenuItem>
    );
  if (state === "collapsed" && !isMobile)
    return (
      <SidebarMenuItem>
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <SidebarMenuButton
              type="button"
              isActive={active}
              tooltip={item.label}
              aria-label={`Buka menu ${item.label}`}
            >
              <item.icon />
              <span>{item.label}</span>
            </SidebarMenuButton>
          </DropdownMenuTrigger>
          <DropdownMenuContent
            side="right"
            align="start"
            sideOffset={8}
            className="min-w-48"
          >
            <DropdownMenuLabel>{item.label}</DropdownMenuLabel>
            <DropdownMenuSeparator />
            <DropdownMenuItem
              aria-current={tab === item.id ? "page" : undefined}
              onSelect={() => onNavigate(item.id)}
            >
              Ringkasan {item.label}
            </DropdownMenuItem>
            {children.map((child) => (
              <DropdownMenuItem
                key={child.id}
                aria-current={tab === child.id ? "page" : undefined}
                onSelect={() => onNavigate(child.id)}
              >
                <child.icon />
                <span>{child.label}</span>
              </DropdownMenuItem>
            ))}
          </DropdownMenuContent>
        </DropdownMenu>
      </SidebarMenuItem>
    );
  return (
    <Collapsible
      asChild
      open={open}
      onOpenChange={(value) => setExpanded({ path: pathname, open: value })}
      className="group/collapsible"
    >
      <SidebarMenuItem>
        <CollapsibleTrigger asChild>
          <SidebarMenuButton
            type="button"
            isActive={active}
            tooltip={item.label}
          >
            <item.icon />
            <span>{item.label}</span>
            <ChevronRight
              aria-hidden="true"
              className="ml-auto motion-safe:transition-transform motion-safe:duration-200 group-data-[state=open]/collapsible:rotate-90"
            />
          </SidebarMenuButton>
        </CollapsibleTrigger>
        <CollapsibleContent>
          <SidebarMenuSub>
            <SidebarMenuSubItem>
              <SidebarMenuSubButton asChild isActive={tab === item.id}>
                <button
                  type="button"
                  aria-current={tab === item.id ? "page" : undefined}
                  onClick={() => onNavigate(item.id)}
                >
                  <span>Ringkasan</span>
                </button>
              </SidebarMenuSubButton>
            </SidebarMenuSubItem>
            {children.map((child) => (
              <SidebarMenuSubItem key={child.id}>
                <SidebarMenuSubButton asChild isActive={tab === child.id}>
                  <button
                    type="button"
                    aria-current={tab === child.id ? "page" : undefined}
                    onClick={() => onNavigate(child.id)}
                  >
                    <span>{child.label}</span>
                  </button>
                </SidebarMenuSubButton>
              </SidebarMenuSubItem>
            ))}
          </SidebarMenuSub>
        </CollapsibleContent>
      </SidebarMenuItem>
    </Collapsible>
  );
}

export function NavMain({
  items,
  tab,
  onNavigate,
}: {
  items: NavigationItem[];
  tab: string;
  onNavigate: (tab: string) => void;
}) {
  return (
    <SidebarMenu>
      {items.map((item) => (
        <NavItem key={item.id} item={item} tab={tab} onNavigate={onNavigate} />
      ))}
    </SidebarMenu>
  );
}
