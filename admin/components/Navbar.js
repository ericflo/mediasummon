import React from 'react';
import Link from 'next/link';

function Logo() {
  return (
    <React.Fragment>
      <Link href="/">
          <img
            width="72"
            height="72"
            style={{padding: 8, marginLeft: 4}}
            src="/static/images/mediasummon-logo-transp.png"
            alt="Mediasummon Logo" />
      </Link>
      <Link href="/" className="uk-navbar-item uk-logo">
        Mediasummon
      </Link>
    </React.Fragment>
  );
}

function LoggedInNavbar(userConfig) {
  return (
    <nav className="uk-navbar-container" uk-navbar="true">
      <div className="uk-navbar-left">
        <Logo />
      </div>
      <div className="uk-navbar-right">
        <ul className="uk-navbar-nav">
          <li>
            <Link href="/settings">
              Settings
            </Link>
          </li>
          <li>
            <Link href="/logout">
              Logout
            </Link>
          </li>
        </ul>
      </div>
    </nav>
  );
}

function LoggedOutNavbar() {
  return (
    <nav className="uk-navbar-container" uk-navbar="true">
      <div className="uk-navbar-left">
        <Logo />
      </div>
      <div className="uk-navbar-right">
        <ul className="uk-navbar-nav">
          <li>
            <Link href="/login">
              Login
            </Link>
          </li>
        </ul>
      </div>
    </nav>
  );
}

export default function Navbar({ userConfig }) {
  return userConfig ? LoggedInNavbar(userConfig) : LoggedOutNavbar();
}