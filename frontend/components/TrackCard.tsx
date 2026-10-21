import * as React from "react";
import type {TrackData} from "../data/sampleHomeData";
import trackPlaceholder from "../assets/placeholders/track-placeholder.svg";

type TrackCardProps = {
    track: TrackData;
};

export default function TrackCard({track}: TrackCardProps) {
    const coverSrc = track.coverArt || trackPlaceholder;

    return (
        <article className="media-card track-card card card-holo">
            <div className="media-card-thumb">
                <img
                    src={coverSrc}
                    alt={track.coverArt ? `${track.title} cover art` : "Track cover placeholder"}
                    loading="lazy"
                />
                <div className="media-card-overlay">
                    <span className="overlay-chip">{track.genre}</span>
                    <span className="overlay-chip">{track.duration}</span>
                </div>
            </div>
            <div className="media-card-body">
                <h5 className="media-card-title" title={track.title}>{track.title}</h5>
                <p className="media-card-meta" title={track.artist}>{track.artist}</p>
                <p className="media-card-submeta" title={track.album}>
                    {track.album}
                    {track.year ? ` · ${track.year}` : ""}
                </p>
            </div>
        </article>
    );
}
