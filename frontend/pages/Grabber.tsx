import * as React from "react";
import {
    getSampleGrabberQueue,
    getSampleGrabberResults,
    truncateTitle,
    type GrabberQueueItem,
    type GrabberSearchResult,
} from "../data/sampleGrabberData";

function QueueToggleIcon({open}: {open: boolean}) {
    return (
        <svg viewBox="0 0 24 24" aria-hidden="true" focusable="false">
            {open ? (
                // Left-pointing arrow when queue is expanded
                <path
                    fill="currentColor"
                    d="M15.41 7.41 14 6l-6 6 6 6 1.41-1.41L10.83 12z"
                />
            ) : (
                // Down-pointing arrow when queue is hidden
                <path
                    fill="currentColor"
                    d="M7.41 8.59 12 13.17l4.59-4.58L18 10l-6 6-6-6z"
                />
            )}
        </svg>
    );
}

function QueuePanel({
    queue,
    onCancel,
}: {
    queue: GrabberQueueItem[];
    onCancel: (id: string) => void;
}) {
    return (
        <>
            <h2 className="grabber-queue-title">Download Queue</h2>
            {queue.length === 0 ? (
                <p className="grabber-empty">Queue is empty.</p>
            ) : (
                <ul className="grabber-queue-list">
                    {queue.map((item) => (
                        <li key={item.id} className="grabber-queue-item">
                            <span className="grabber-queue-item-title" title={item.title}>
                                {truncateTitle(item.title, 40)}
                            </span>
                            <div className="grabber-queue-item-actions">
                                <span className="badge badge-info grabber-queue-status">
                                    {item.status}
                                </span>
                                <button
                                    type="button"
                                    className="btn btn-danger btn-sm grabber-queue-cancel"
                                    onClick={() => onCancel(item.id)}
                                >
                                    Cancel
                                </button>
                            </div>
                        </li>
                    ))}
                </ul>
            )}
        </>
    );
}

export default function Grabber() {
    const [query, setQuery] = React.useState("");
    const [results, setResults] = React.useState<GrabberSearchResult[]>([]);
    const [hasSearched, setHasSearched] = React.useState(false);
    const [queueOpen, setQueueOpen] = React.useState(false);
    const [queue, setQueue] = React.useState<GrabberQueueItem[]>(() => getSampleGrabberQueue());

    const cancelQueueItem = (id: string) => {
        setQueue((current) => current.filter((item) => item.id !== id));
    };

    const queueDownload = (item: GrabberSearchResult) => {
        setQueue((current) => {
            if (current.some((queued) => queued.id === item.id)) {
                return current;
            }
            return [
                ...current,
                {
                    id: item.id,
                    title: item.title,
                    status: "queued",
                },
            ];
        });
    };

    const runSearch = (event?: React.FormEvent) => {
        event?.preventDefault();
        setHasSearched(true);
        setResults(getSampleGrabberResults());
    };

    return (
        <div className={`page-shell grabber-page${queueOpen ? " is-queue-open" : ""}`}>
            <header className="page-header grabber-header">
                <div className="grabber-header-text">
                    <h1>Grabber</h1>
                    <p>Search YouTube and queue downloads into the collection.</p>
                </div>
                <button
                    type="button"
                    className={`grabber-queue-toggle${queueOpen ? " is-open" : ""}`}
                    aria-label={queueOpen ? "Hide download queue" : "Show download queue"}
                    aria-expanded={queueOpen}
                    aria-controls="grabber-queue-drawer"
                    onClick={() => setQueueOpen((open) => !open)}
                >
                    <QueueToggleIcon open={queueOpen} />
                </button>
            </header>

            <div className="grabber-body">
                <section className="grabber-main">
                    <aside
                        id="grabber-queue-drawer"
                        className={`grabber-queue grabber-queue-drawer card card-holo${queueOpen ? " is-open" : ""}`}
                        aria-label="Download queue"
                        hidden={!queueOpen}
                    >
                        <QueuePanel queue={queue} onCancel={cancelQueueItem} />
                    </aside>

                    <form className="grabber-search" onSubmit={runSearch}>
                        <input
                            className="form-input grabber-search-input"
                            type="search"
                            name="q"
                            value={query}
                            onChange={(event) => setQuery(event.target.value)}
                            placeholder="Search YouTube…"
                            aria-label="Search YouTube"
                        />
                        <button className="btn btn-primary grabber-search-btn" type="submit">
                            Search
                        </button>
                    </form>

                    <div className="grabber-results">
                        {!hasSearched ? (
                            <p className="grabber-empty">Enter a query and search to see results.</p>
                        ) : (
                            <ul className="grabber-result-list">
                                {results.map((item) => {
                                    const alreadyQueued = queue.some(
                                        (queued) => queued.id === item.id,
                                    );

                                    return (
                                        <li key={item.id} className="grabber-result-card holo-frame">
                                            <img
                                                className="grabber-result-thumb"
                                                src={item.thumbnail}
                                                alt=""
                                                loading="lazy"
                                            />
                                            <div className="grabber-result-body">
                                                <h2
                                                    className="grabber-result-title"
                                                    title={item.title}
                                                >
                                                    {truncateTitle(item.title, 40)}
                                                </h2>
                                                <button
                                                    type="button"
                                                    className="btn btn-primary btn-sm grabber-result-download"
                                                    disabled={alreadyQueued}
                                                    onClick={() => queueDownload(item)}
                                                >
                                                    {alreadyQueued ? "Queued" : "Download"}
                                                </button>
                                            </div>
                                        </li>
                                    );
                                })}
                            </ul>
                        )}
                    </div>
                </section>

                <aside
                    className="grabber-queue grabber-queue-sidebar card card-holo"
                    aria-label="Download queue"
                >
                    <QueuePanel queue={queue} onCancel={cancelQueueItem} />
                </aside>
            </div>
        </div>
    );
}
