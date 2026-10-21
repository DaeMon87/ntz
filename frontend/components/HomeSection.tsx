import * as React from "react";

type HomeSectionProps = {
    title: string;
    children: React.ReactNode;
};

export default function HomeSection({title, children}: HomeSectionProps) {
    return (
        <section className="home-section section">
            <div className="home-section-head recommendation-row-head">
                <h2 className="section-title">{title}</h2>
                <a className="home-section-link" href="#">View All</a>
            </div>
            <div className="home-section-scroller">
                <div className="home-section-grid">
                    {children}
                </div>
            </div>
        </section>
    );
}
