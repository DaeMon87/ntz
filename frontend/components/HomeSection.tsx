import * as React from "react";
import {Link} from "react-router-dom";

type HomeSectionProps = {
    title: string;
    viewAllTo?: string;
    children: React.ReactNode;
};

export default function HomeSection({title, viewAllTo, children}: HomeSectionProps) {
    return (
        <section className="home-section section">
            <div className="home-section-head recommendation-row-head">
                <h2 className="section-title">{title}</h2>
                {viewAllTo ? (
                    <Link className="home-section-link" to={viewAllTo}>View All</Link>
                ) : null}
            </div>
            <div className="home-section-scroller">
                <div className="home-section-grid">
                    {children}
                </div>
            </div>
        </section>
    );
}
