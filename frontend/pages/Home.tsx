import * as React from "react";
import {Link} from "react-router-dom";
import ButtonControl from "../components/ButtonControl";

export default function Home (){
    return (
        <div>
            <div>Home</div>
            <Link to="/about">About page</Link>
            <Link to="/library">Collection</Link>
            <ButtonControl onClick={undefined} disabled={false} className={"download"}>what is this</ButtonControl>
            <ButtonControl className="btn btn-primary" onClick={undefined} disabled={false}>
                Download
            </ButtonControl>
        </div>
    );
}