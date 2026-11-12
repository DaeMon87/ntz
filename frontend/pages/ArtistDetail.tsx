import * as React from "react";
import {Link, useParams} from "react-router-dom";
import {
    getAlbumsByArtistId,
    getArtistById,
    getTracksByAlbumId,
} from "../data/sampleHomeData";
import artistPlaceholder from "../assets/placeholders/artist-placeholder.svg";

export default function ArtistDetail() {
    const {id} = useParams();
    const artist = id ? getArtistById(id) : undefined;
    const artistAlbums = artist ? getAlbumsByArtistId(artist.id) : [];
    const [expandedAlbumIds, setExpandedAlbumIds] = React.useState<Set<string>>(
        () => new Set(),
    );

    if (!artist) {
        return (
            <div className="page-shell">
                <header className="page-header">
                    <h1>Artist not found</h1>
                    <p>
                        <Link className="detail-inline-link" to="/artists">Back to Artists</Link>
                    </p>
                </header>
            </div>
        );
    }

    const imageSrc = artist.image || artistPlaceholder;

    const toggleAlbum = (albumId: string) => {
        setExpandedAlbumIds((current) => {
            const next = new Set(current);
            if (next.has(albumId)) {
                next.delete(albumId);
            } else {
                next.add(albumId);
            }
            return next;
        });
    };

    return (
        <div className="page-shell">
            <div className="detail-layout">
                <div className="detail-hero-art">
                    <img
                        src={imageSrc}
                        alt={artist.image ? artist.name : "Artist placeholder"}
                    />
                </div>
                <div className="detail-content">
                    <p className="detail-eyebrow">Artist</p>
                    <h1 className="detail-title">{artist.name}</h1>
                    <dl className="detail-fields">
                        <div>
                            <dt>Albums</dt>
                            <dd>{artistAlbums.length}</dd>
                        </div>
                    </dl>
                </div>
            </div>

            <section className="detail-section">
                <h2 className="detail-section-title">Albums</h2>
                <div className="detail-album-list">
                    {artistAlbums.map((album) => {
                        const albumTracks = getTracksByAlbumId(album.id);
                        const expanded = expandedAlbumIds.has(album.id);

                        return (
                            <div key={album.id} className="detail-album-block holo-frame">
                                <div
                                    className={`detail-album-head${expanded ? " is-open" : ""}`}
                                    role="button"
                                    tabIndex={0}
                                    aria-expanded={expanded}
                                    aria-controls={`album-tracks-${album.id}`}
                                    onClick={() => toggleAlbum(album.id)}
                                    onKeyDown={(event) => {
                                        if (event.key === "Enter" || event.key === " ") {
                                            event.preventDefault();
                                            toggleAlbum(album.id);
                                        }
                                    }}
                                >
                                    <span className="detail-expand-indicator" aria-hidden="true">
                                        ▸
                                    </span>
                                    <Link
                                        className="detail-album-name"
                                        to={`/albums/${album.id}`}
                                        onClick={(event) => event.stopPropagation()}
                                    >
                                        {album.name}
                                    </Link>
                                    <span className="detail-track-meta">{album.year}</span>
                                    <span className="detail-track-meta">
                                        {albumTracks.length} tracks
                                    </span>
                                </div>
                                <div
                                    id={`album-tracks-${album.id}`}
                                    className={`detail-album-tracks${expanded ? " is-open" : ""}`}
                                >
                                    <div className="detail-album-tracks-inner">
                                        <ol className="detail-track-list detail-track-list-nested">
                                            {albumTracks.map((track) => (
                                                <li key={track.id} className="detail-track-row">
                                                    <span className="detail-track-num">
                                                        {track.trackNumber}
                                                    </span>
                                                    <Link
                                                        className="detail-track-title"
                                                        to={`/tracks/${track.id}`}
                                                    >
                                                        {track.title}
                                                    </Link>
                                                    <span className="detail-track-meta">
                                                        {track.duration}
                                                    </span>
                                                </li>
                                            ))}
                                        </ol>
                                    </div>
                                </div>
                            </div>
                        );
                    })}
                </div>
            </section>
        </div>
    );
}
