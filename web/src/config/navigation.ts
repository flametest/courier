// Sidebar navigation config — the single source of truth for the console menu.
export type NavItem = {
  key: string;
  title: string;
  icon: string; // iconify name, e.g. "solar:server-square-bold"
  href: string;
};

export type NavSection = {
  key: string;
  title: string;
  items: NavItem[];
};

export type ModuleDef = {
  key: string;
  title: string;
  icon: string;
  sections: NavSection[];
};

export const modules: ModuleDef[] = [
  {
    key: "courier",
    title: "Notification",
    icon: "solar:bell-bold",
    sections: [
      {
        key: "config",
        title: "Configuration",
        items: [
          {
            key: "providers",
            title: "Email Providers",
            icon: "solar:server-square-bold",
            href: "/providers",
          },
          {
            key: "templates",
            title: "Email Templates",
            icon: "solar:document-text-bold",
            href: "/templates",
          },
        ],
      },
      {
        key: "ops",
        title: "Operations",
        items: [
          {
            key: "logs",
            title: "Send Logs",
            icon: "solar:clipboard-list-bold",
            href: "/logs",
          },
          {
            key: "send",
            title: "Test Send",
            icon: "solar:letter-bold",
            href: "/send",
          },
        ],
      },
    ],
  },
];
