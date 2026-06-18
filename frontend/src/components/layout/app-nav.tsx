import Link from "next/link";

const links = [
  { href: "/", label: "Dashboard" },
  { href: "/investigations", label: "Investigations" },
  { href: "/entities", label: "Entities" },
  { href: "/timeline", label: "Timeline" },
  { href: "/evidence", label: "Evidence" },
  { href: "/geoint", label: "GEOINT" },
  { href: "/settings", label: "Settings" },
];

export function AppNav() {
  return (
    <nav className="flex gap-4 text-sm">
      {links.map((l) => (
        <Link key={l.href} href={l.href} className="text-slate-400 hover:text-sky-400 transition-colors">
          {l.label}
        </Link>
      ))}
    </nav>
  );
}
