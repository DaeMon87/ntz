import * as React from "react";
import {Outlet} from "react-router-dom";
import NavBar from "./NavBar";

export default function AppLayout() {
    return (
        <>
            <NavBar />
            <main className="site-main">
                <Outlet />
            </main>
        </>
    );
}
