import React from 'react';
import { BrowserRouter as Router, Routes, Route, Link } from 'react-router-dom';
import Characters from './pages/Characters';
import Stories from './pages/Stories';
import './App.css';

function App() {
  return (
    <Router>
      <div className="App">
        <nav className="navbar">
          <h1>Генератор мини-историй</h1>
          <div className="nav-links">
            <Link to="/">Персонажи</Link>
            <Link to="/stories">Рассказы</Link>
          </div>
        </nav>
        <main className="main-content">
          <Routes>
            <Route path="/" element={<Characters />} />
            <Route path="/stories" element={<Stories />} />
          </Routes>
        </main>
      </div>
    </Router>
  );
}

export default App;
