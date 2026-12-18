import { Link, NavLink, Outlet } from "react-router";
import { publicNav } from "@/app/navigation";
import { buttonClasses } from "@/components/ui";
import { useAuth } from "@/features/auth/authContext";
import { cn } from "@/lib/cn";
import { Logo } from "./Logo";
import { SkipLink } from "./SkipLink";

/** Layout for pages anyone can see: landing, login, register, status. */
export function PublicLayout() {
  const { status } = useAuth();
  return (
    <div className="flex min-h-screen flex-col">
      <SkipLink />
      <header className="border-b border-line bg-surface">
        <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-x-6 gap-y-2 px-4 py-3">
          <Logo />
          <nav
            aria-label="Site"
            className="order-3 w-full sm:order-none sm:w-auto"
          >
            <ul className="flex gap-1 overflow-x-auto">
              {publicNav.map((item) => (
                <li key={item.to}>
                  <NavLink
                    to={item.to}
                    end={item.end}
                    className={({ isActive }) =>
                      cn(
                        "inline-flex min-h-11 items-center rounded-lg px-3 text-sm font-medium whitespace-nowrap",
                        isActive
                          ? "text-brand-700"
                          : "text-ink-muted hover:text-ink",
                      )
                    }
                  >
                    {item.label}
                  </NavLink>
                </li>
              ))}
            </ul>
          </nav>
          <div className="flex gap-2">
            {status === "signedIn" ? (
              <Link to="/app" className={buttonClasses("primary", "sm")}>
                Go to my dashboard
              </Link>
            ) : (
              <>
                <Link to="/login" className={buttonClasses("ghost", "sm")}>
                  Log in
                </Link>
                <Link to="/register" className={buttonClasses("primary", "sm")}>
                  Get started
                </Link>
              </>
            )}
          </div>
        </div>
      </header>
      <main id="main" tabIndex={-1} className="flex-1 outline-none">
        <Outlet />
      </main>
      <footer className="border-t border-line bg-surface">
        <div className="mx-auto flex max-w-6xl flex-wrap justify-between gap-2 px-4 py-6 text-sm text-ink-subtle">
          <p>
            © {new Date().getFullYear()} Engineering Quest ·{" "}
            <Link to="/privacy" className="underline">
              Privacy
            </Link>{" "}
            ·{" "}
            <Link to="/terms" className="underline">
              Terms
            </Link>{" "}
            ·{" "}
            <Link to="/status" className="underline">
              Status
            </Link>
          </p>
          <p>
            Practice questions are written by the Engineering Quest team and are
            not official GATE questions.
          </p>
        </div>
      </footer>
    </div>
  );
}
