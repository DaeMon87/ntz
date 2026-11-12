import * as React from "react";
import {Link, useParams} from "react-router-dom";
import {getTrackById} from "../data/sampleHomeData";
import trackPlaceholder from "../assets/placeholders/track-placeholder.svg";

export default function TrackDetail() {
    const {id} = useParams();
    const track = id ? getTrackById(id) : undefined;

    if (!track) {
        return (
            <div className="page-shell">
                <header className="page-header">
                    <h1>Track not found</h1>
                    <p>
                        <Link className="detail-inline-link" to="/tracks">Back to Tracks</Link>
                    </p>
                </header>
            </div>
        );
    }

    const coverSrc = track.coverArt || trackPlaceholder;

    return (
        <div className="page-shell">
            <div className="detail-layout">
                <div className="detail-hero-art">
                    <img
                        src={coverSrc}
                        alt={track.coverArt ? `${track.title} cover art` : "Track cover placeholder"}
                    />
                </div>
                <div className="detail-content">
                    <p className="detail-eyebrow">Track</p>
                    <h1 className="detail-title">{track.title}</h1>
                    <dl className="detail-fields">
                        <div>
                            <dt>Artist</dt>
                            <dd>
                                <Link className="detail-inline-link" to={`/artists/${track.artistId}`}>
                                    {track.artist}
                                </Link>
                            </dd>
                        </div>
                        <div>
                            <dt>Album</dt>
                            <dd>
                                <Link className="detail-inline-link" to={`/albums/${track.albumId}`}>
                                    {track.album}
                                </Link>
                            </dd>
                        </div>
                        <div>
                            <dt>Track No.</dt>
                            <dd>{track.trackNumber}</dd>
                        </div>
                        <div>
                            <dt>Duration</dt>
                            <dd>{track.duration}</dd>
                        </div>
                        <div>
                            <dt>Year</dt>
                            <dd>{track.year}</dd>
                        </div>
                        <div>
                            <dt>Genre</dt>
                            <dd>
                                <Link className="detail-inline-link" to="/genres">
                                    {track.genre}
                                </Link>
                            </dd>
                        </div>
                    </dl>
                </div>
            </div>
        </div>
    );
}
