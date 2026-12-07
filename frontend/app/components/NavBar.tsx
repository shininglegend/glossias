import { NavLink, useLocation } from "react-router";
import { useMemo } from "react";
import { Show, UserButton, SignInButton } from "@clerk/react-router";
import { useUserContext, isUserAdminOfCourses } from "../contexts/UserContext";
import Button from "./ui/Button";

export default function NavBar() {
  const location = useLocation();
  const { userInfo, loading } = useUserContext();
  const isAdmin = useMemo(
    () => location.pathname.startsWith("/admin"),
    [location.pathname],
  );

  return (
    <header className="sticky top-0 z-50 bg-primary-800 text-white border-b border-white/10">
      <div className="max-w-6xl mx-auto px-4 py-1 flex items-center justify-between gap-4">
        <NavLink to="/" className="font-bold tracking-tight text-2xl">
          <img
            src="/logo.png"
            alt="Glossias Logo"
            className="inline-block h-11 w-11 -my-1.5 mr-1.5"
          />
          Glossias
        </NavLink>

        <nav className="inline-flex items-center gap-2" aria-label="Primary">
          <NavItem to="/" end>
            Stories
          </NavItem>
          <NavItem to="/worksheets">Worksheets</NavItem>
          {isUserAdminOfCourses(userInfo) && (
            <NavItem to="/admin">Admin</NavItem>
          )}
          {/* User management */}
          <UserButton />
          <Show when="signed-out">
            <SignInButton>
              <Button className="button">Sign In</Button>
            </SignInButton>
          </Show>
          <Show when="signed-in">
            {userInfo && !loading && (
              <div className="text-xs text-slate-300">
                {userInfo.is_super_admin ? (
                  <span className="bg-red-500/20 text-red-300 px-2 py-1 rounded">
                    Super Admin
                  </span>
                ) : userInfo.course_admin_rights &&
                  userInfo.course_admin_rights.length > 0 ? (
                  <span className="bg-primary-500/20 text-primary-300 px-2 py-1 rounded">
                    Course Admin
                  </span>
                ) : (
                  <span className="text-slate-400">User</span>
                )}
              </div>
            )}
          </Show>
        </nav>
      </div>

      {isAdmin && (
        <div
          role="navigation"
          aria-label="Admin"
          className="border-t border-white/15"
        >
          <div className="max-w-6xl mx-auto px-4 py-1 flex flex-wrap items-center justify-center gap-x-3 gap-y-0.5">
            <NavItem to="/admin" end>
              Dashboard
            </NavItem>
            <NavGroup label="People">
              {userInfo?.is_super_admin && (
                <NavItem to="/admin/courses">Courses</NavItem>
              )}
              <NavItem to="/admin/users">Users</NavItem>
            </NavGroup>
            <NavGroup label="Content">
              <NavItem to="/admin/stories/add">Add Story</NavItem>
              <NavItem to="/admin/worksheets">Editor</NavItem>
              <NavItem to="/admin/worksheets/library">Libraries</NavItem>
              <NavItem to="/admin/worksheets/rich-text">Rich text</NavItem>
            </NavGroup>
            {isUserAdminOfCourses(userInfo) && (
              <NavGroup label="Students">
                <NavItem to="/admin/performance">Performance</NavItem>
                <NavItem to="/admin/worksheets/gradebook">Gradebook</NavItem>
              </NavGroup>
            )}
            {userInfo?.is_super_admin && (
              <NavGroup label="Admin">
                <NavItem to="/admin/system">System</NavItem>
              </NavGroup>
            )}
          </div>
        </div>
      )}
    </header>
  );
}

function NavGroup({
  label,
  children,
}: {
  label: string;
  children: React.ReactNode;
}) {
  return (
    <div
      role="group"
      aria-label={label}
      className="flex items-center gap-1 pl-3 border-l border-white/15"
    >
      <span className="text-[10px] uppercase tracking-wider text-slate-400 mr-1">
        {label}
      </span>
      {children}
    </div>
  );
}

function NavItem({
  to,
  end,
  children,
}: {
  to: string;
  end?: boolean;
  children: React.ReactNode;
}) {
  return (
    <NavLink
      to={to}
      end={end}
      className={({ isActive }) =>
        [
          "px-2 py-0.5 rounded-md text-slate-300 hover:text-white hover:bg-white/10",
          isActive ? "bg-primary-500/20 text-white" : "",
        ]
          .filter(Boolean)
          .join(" ")
      }
    >
      {children}
    </NavLink>
  );
}
