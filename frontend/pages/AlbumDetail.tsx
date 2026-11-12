import * as React from "react";
import {Link, useParams} from "react-router-dom";
import {getAlbumById, getTracksByAlbumId} from "../data/sampleHomeData";
import trackPlaceholder from "../assets/placeholders/track-placeholder.svg";

export default function AlbumDetail() {
    const {id} = useParams();
    const album = id ? getAlbumById(id) : undefined;
    const albumTracks = album ? getTracksByAlbumId(album.id) : [];

    if (!album) {
        return (
            <div className="page-shell">
                <header className="page-header">
                    <h1>Album not found</h1>
                    <p>
                        <Link className="detail-inline-link" to="/albums">Back to Albums</Link>
                    </p>
                </header>
            </div>
        );
    }

    const coverSrc = album.coverArt || trackPlaceholder;

    return (
        <div className="page-shell">
            <div className="detail-layout">
                <div className="detail-hero-art">
                    <img
                        src={coverSrc}
                        alt={album.coverArt ? `${album.name} cover art` : "Album cover placeholder"}
                    />
                </div>
                <div className="detail-content">
                    <p className="detail-eyebrow">Album</p>
                    <h1 className="detail-title">{album.name}</h1>
                    <dl className="detail-fields">
                        <div>
                            <dt>Artist</dt>
                            <dd>
                                <Link className="detail-inline-link" to={`/artists/${album.artistId}`}>
                                    {album.artist}
                                </Link>
                            </dd>
                        </div>
                        <div>
                            <dt>Year</dt>
                            <dd>{album.year}</dd>
                        </div>
                        <div>
                            <dt>Tracks</dt>
                            <dd>{albumTracks.length}</dd>
                        </div>
                    </dl>
                </div>
            </div>

            <section className="detail-section">
                <h2 className="detail-section-title">Tracks</h2>
                <ol className="detail-track-list">
                    {albumTracks.map((track) => (
                        <li key={track.id} className="detail-track-row holo-frame">
                            <span className="detail-track-num">{track.trackNumber}</span>
                            <Link className="detail-track-title" to={`/tracks/${track.id}`}>
                                {track.title}
                            </Link>
                            <span className="detail-track-meta">{track.duration}</span>
                            <span className="detail-track-meta">{track.genre}</span>
                        </li>
                    ))}
                </ol>
            </section>
        </div>
    );
}
