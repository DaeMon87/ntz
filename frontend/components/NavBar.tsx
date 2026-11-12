import * as React from "react";
import {NavLink, useLocation} from "react-router-dom";

function HomeIcon() {
    return (
        <svg viewBox="0 0 24 24" aria-hidden="true" focusable="false">
            <path
                fill="currentColor"
                d="M12 3 3 10.2V21h6.5v-6h5V21H21V10.2L12 3Zm7 16.5h-3.5v-6h-7v6H5v-8.7L12 5.2l7 5.6v8.7Z"
            />
        </svg>
    );
}

function TracksIcon() {
    return (
        <svg viewBox="0 0 24 24" aria-hidden="true" focusable="false">
            <path
                fill="currentColor"
                d="M12 3v10.55A4 4 0 1 0 14 17V7h4V3h-6ZM8 19a2 2 0 1 1 0-4 2 2 0 0 1 0 4Z"
            />
        </svg>
    );
}

function AlbumsIcon() {
    return (
        <svg viewBox="0 0 24 24" aria-hidden="true" focusable="false">
            <path
                fill="currentColor"
                d="M12 2a10 10 0 1 0 10 10A10 10 0 0 0 12 2Zm0 18a8 8 0 1 1 8-8 8 8 0 0 1-8 8Zm0-13a5 5 0 1 0 5 5 5 5 0 0 0-5-5Zm0 8a3 3 0 1 1 3-3 3 3 0 0 1-3 3Z"
            />
        </svg>
    );
}

function ArtistsIcon() {
    return (
        <svg viewBox="0 0 24 24" aria-hidden="true" focusable="false">
            <path
                fill="currentColor"
                d="M16 11a3 3 0 1 0-3-3 3 3 0 0 0 3 3Zm-8 0a3 3 0 1 0-3-3 3 3 0 0 0 3 3Zm0 2c-2.33 0-7 1.17-7 3.5V19h14v-2.5C15 14.17 10.33 13 8 13Zm8 0c-.29 0-.62.02-.97.05A4.73 4.73 0 0 1 17 16.5V19h6v-2.5C23 14.17 18.33 13 16 13Z"
            />
        </svg>
    );
}

function GenresIcon() {
    return (
        <svg viewBox="0 0 512 512" aria-hidden="true" focusable="false">
            <path
                fill="currentColor"
                d="M32.5 96l0 149.5c0 17 6.7 33.3 18.7 45.3l192 192c25 25 65.5 25 90.5 0L483.2 333.3c25-25 25-65.5 0-90.5l-192-192C279.2 38.7 263 32 246 32L96.5 32c-35.3 0-64 28.7-64 64zm112 16a32 32 0 1 1 0 64 32 32 0 1 1 0-64z"
            />
        </svg>
    );
}

function GrabberIcon() {
    return (
        <svg viewBox="0 0 24 24" aria-hidden="true" focusable="false">
            <path
                fill="currentColor"
                d="M12 3v10.2l3.6-3.6 1.4 1.4L12 17 7 11l1.4-1.4L12 13.2V3h0ZM5 19h14v2H5v-2Z"
            />
        </svg>
    );
}

function StatisticsIcon() {
    return (
        <svg viewBox="0 0 24 24" aria-hidden="true" focusable="false">
            <path
                fill="currentColor"
                d="M4 19h16v2H4v-2Zm2-2h2V9H6v8Zm4 0h2V5h-2v12Zm4 0h2v-6h-2v6Zm4 0h2V7h-2v10Z"
            />
        </svg>
    );
}

function SettingsIcon() {
    return (
        <svg viewBox="0 0 24 24" aria-hidden="true" focusable="false">
            <path
                fill="currentColor"
                d="M19.14 12.94c.04-.31.06-.63.06-.94s-.02-.63-.06-.94l2.03-1.58a.5.5 0 0 0 .12-.64l-1.92-3.32a.5.5 0 0 0-.6-.22l-2.39.96a7.07 7.07 0 0 0-1.63-.94l-.36-2.54A.5.5 0 0 0 13.9 2h-3.8a.5.5 0 0 0-.49.42l-.36 2.54c-.59.24-1.13.55-1.63.94l-2.39-.96a.5.5 0 0 0-.6.22L2.71 8.48a.5.5 0 0 0 .12.64l2.03 1.58c-.04.31-.06.63-.06.94s.02.63.06.94l-2.03 1.58a.5.5 0 0 0-.12.64l1.92 3.32c.14.24.43.34.68.22l2.39-.96c.5.39 1.04.7 1.63.94l.36 2.54c.05.24.25.42.49.42h3.8c.24 0 .44-.18.49-.42l.36-2.54c.59-.24 1.13-.55 1.63-.94l2.39.96c.25.1.54 0 .68-.22l1.92-3.32a.5.5 0 0 0-.12-.64l-2.03-1.58ZM12 15.5A3.5 3.5 0 1 1 12 8a3.5 3.5 0 0 1 0 7.5Z"
            />
        </svg>
    );
}

function MenuIcon({open}: {open: boolean}) {
    return (
        <svg viewBox="0 0 24 24" aria-hidden="true" focusable="false">
            {open ? (
                <path
                    fill="currentColor"
                    d="M18.3 5.71 12 12l6.3 6.29-1.41 1.42L10.59 13.4 4.3 19.71 2.89 18.3 9.17 12 2.89 5.71 4.3 4.29l6.29 6.3 6.29-6.3z"
                />
            ) : (
                <path
                    fill="currentColor"
                    d="M3 6h18v2H3V6zm0 5h18v2H3v-2zm0 5h18v2H3v-2z"
                />
            )}
        </svg>
    );
}

type TextLink = {
    to: string;
    label: string;
    icon: React.ReactNode;
    end?: boolean;
};

const homeLink: TextLink = {
    to: "/",
    label: "Ntz",
    icon: <HomeIcon />,
    end: true,
};

const textLinks: TextLink[] = [
    {to: "/tracks", label: "Tracks", icon: <TracksIcon />},
    {to: "/albums", label: "Albums", icon: <AlbumsIcon />},
    {to: "/artists", label: "Artists", icon: <ArtistsIcon />},
    {to: "/genres", label: "Genres", icon: <GenresIcon />},
    {to: "/grab", label: "Grabber", icon: <GrabberIcon />},
];

const iconLinks = [
    {to: "/statistics", label: "Statistics", icon: <StatisticsIcon />},
    {to: "/settings", label: "Settings", icon: <SettingsIcon />},
] as const;

function linkClassName(base: string) {
    return ({isActive}: {isActive: boolean}) =>
        `${base}${isActive ? " is-active" : ""}`;
}

function TextNavLabel({label, icon}: {label: string; icon: React.ReactNode}) {
    return (
        <>
            <span className="site-nav-link-icon">{icon}</span>
            <span className="site-nav-link-text">{label}</span>
        </>
    );
}

export default function NavBar() {
    const location = useLocation();
    const navRef = React.useRef<HTMLElement>(null);
    const measureRef = React.useRef<HTMLDivElement>(null);
    const menuRef = React.useRef<HTMLDivElement>(null);
    const [compact, setCompact] = React.useState(false);
    const [menuOpen, setMenuOpen] = React.useState(false);

    const updateCompactMode = React.useCallback(() => {
        const nav = navRef.current;
        const measure = measureRef.current;
        if (!nav || !measure) {
            return;
        }

        const needed = measure.scrollWidth;
        const available = nav.clientWidth;
        setCompact(needed > available);
    }, []);

    React.useLayoutEffect(() => {
        updateCompactMode();

        const nav = navRef.current;
        if (!nav || typeof ResizeObserver === "undefined") {
            window.addEventListener("resize", updateCompactMode);
            return () => window.removeEventListener("resize", updateCompactMode);
        }

        const observer = new ResizeObserver(() => updateCompactMode());
        observer.observe(nav);
        return () => observer.disconnect();
    }, [updateCompactMode]);

    React.useEffect(() => {
        setMenuOpen(false);
    }, [location.pathname]);

    React.useEffect(() => {
        if (!menuOpen) {
            return;
        }

        const onPointerDown = (event: MouseEvent) => {
            const target = event.target as Node;
            if (navRef.current?.contains(target)) {
                return;
            }
            setMenuOpen(false);
        };

        const onKeyDown = (event: KeyboardEvent) => {
            if (event.key === "Escape") {
                setMenuOpen(false);
            }
        };

        document.addEventListener("mousedown", onPointerDown);
        document.addEventListener("keydown", onKeyDown);
        return () => {
            document.removeEventListener("mousedown", onPointerDown);
            document.removeEventListener("keydown", onKeyDown);
        };
    }, [menuOpen]);

    React.useEffect(() => {
        if (!compact) {
            setMenuOpen(false);
        }
    }, [compact]);

    return (
        <nav ref={navRef} className={`site-nav${compact ? " is-compact" : ""}`} aria-label="Main">
            <div
                ref={measureRef}
                className="site-nav-measure"
                aria-hidden="true"
            >
                <span className="site-nav-link">
                    <TextNavLabel label={homeLink.label} icon={homeLink.icon} />
                </span>
                {textLinks.map((link) => (
                    <span key={link.to} className="site-nav-link">
                        <TextNavLabel label={link.label} icon={link.icon} />
                    </span>
                ))}
                <span className="site-nav-measure-spacer" />
                {iconLinks.map((link) => (
                    <span key={link.to} className="site-nav-icon-link">
                        {link.icon}
                    </span>
                ))}
            </div>

            <div className="site-nav-inner">
                <div className="site-nav-links">
                    <NavLink
                        to={homeLink.to}
                        end={homeLink.end}
                        className={linkClassName("site-nav-link")}
                    >
                        <TextNavLabel label={homeLink.label} icon={homeLink.icon} />
                    </NavLink>

                    {!compact && textLinks.map((link) => (
                        <NavLink
                            key={link.to}
                            to={link.to}
                            className={linkClassName("site-nav-link")}
                        >
                            <TextNavLabel label={link.label} icon={link.icon} />
                        </NavLink>
                    ))}
                </div>

                {!compact ? (
                    <div className="site-nav-icons">
                        {iconLinks.map((link) => (
                            <NavLink
                                key={link.to}
                                to={link.to}
                                aria-label={link.label}
                                title={link.label}
                                className={linkClassName("site-nav-icon-link")}
                            >
                                {link.icon}
                            </NavLink>
                        ))}
                    </div>
                ) : (
                    <button
                        type="button"
                        className={`site-nav-burger${menuOpen ? " is-open" : ""}`}
                        aria-label={menuOpen ? "Close menu" : "Open menu"}
                        aria-expanded={menuOpen}
                        aria-controls="site-nav-menu"
                        onClick={() => setMenuOpen((open) => !open)}
                    >
                        <MenuIcon open={menuOpen} />
                    </button>
                )}
            </div>

            {compact ? (
                <div
                    ref={menuRef}
                    id="site-nav-menu"
                    className={`site-nav-menu${menuOpen ? " is-open" : ""}`}
                    role="menu"
                    aria-hidden={!menuOpen}
                >
                    <div className="site-nav-menu-panel">
                        <div className="site-nav-menu-inner">
                            {textLinks.map((link) => (
                                <NavLink
                                    key={link.to}
                                    to={link.to}
                                    role="menuitem"
                                    tabIndex={menuOpen ? 0 : -1}
                                    className={linkClassName("site-nav-menu-link")}
                                >
                                    <span className="site-nav-menu-icon">{link.icon}</span>
                                    {link.label}
                                </NavLink>
                            ))}
                            <div className="site-nav-menu-divider" />
                            {iconLinks.map((link) => (
                                <NavLink
                                    key={link.to}
                                    to={link.to}
                                    role="menuitem"
                                    tabIndex={menuOpen ? 0 : -1}
                                    className={linkClassName("site-nav-menu-link site-nav-menu-link-icon")}
                                >
                                    <span className="site-nav-menu-icon">{link.icon}</span>
                                    {link.label}
                                </NavLink>
                            ))}
                        </div>
                    </div>
                </div>
            ) : null}
        </nav>
    );
}
