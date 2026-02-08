// src/App.jsx
import { useState } from 'react';
import axios from 'axios';
import './App.css';

function App() {
  const [activeTab, setActiveTab] = useState('text'); // 'text' | 'audio'
  const [input, setInput] = useState('');
  const [file, setFile] = useState(null);
  const [prompt, setPrompt] = useState(''); // Audio instruction
  const [response, setResponse] = useState('');
  const [loading, setLoading] = useState(false);

  // Strip bold markers for cleaner raw text display if desired
  const cleanText = (text) => text.replace(/\*\*/g, '');

  const handleRun = async () => {
    setLoading(true);
    setResponse('');
    
    try {
      const API = 'http://localhost:8080';
      let res;

      if (activeTab === 'text') {
        res = await axios.post(`${API}/process-text`, { query: input });
      } else {
        const formData = new FormData();
        formData.append('audio', file);
        // Send the prompt if user typed one, otherwise backend handles default
        formData.append('prompt', prompt); 
        res = await axios.post(`${API}/process-audio`, formData);
      }
      setResponse(res.data.response);
    } catch (err) {
      setResponse("Error: " + (err.response?.data?.error || err.message));
    } finally {
      setLoading(false);
    }
  };

  return (
    <>
      {/* Navbar */}
      <nav className="navbar">
        <div className="logo">
          <span style={{ fontSize: '24px' }}>⚡</span> Gemini Cortex
        </div>
        <div className="login-link">Enterprise Edition</div>
      </nav>

      <div className="main-container">
        
        {/* Hero Section */}
        <div className="hero-section">
          <h1 className="hero-title">
            Your Content, <span className="highlight">Decoded.</span>
          </h1>
          <p className="hero-subtitle">
            Upload documents or audio recordings to get instant, AI-powered breakdowns, summaries, and transcripts.
          </p>
        </div>

        {/* Interface Card */}
        <div className="interface-card">
          
          {/* Tabs */}
          <div className="tabs-header">
            <button 
              className={`tab-btn ${activeTab === 'text' ? 'active' : ''}`}
              onClick={() => setActiveTab('text')}
            >
              Text Analysis
            </button>
            <button 
              className={`tab-btn ${activeTab === 'audio' ? 'active' : ''}`}
              onClick={() => setActiveTab('audio')}
            >
              Audio Intelligence
            </button>
          </div>

          <div className="card-body">
            {activeTab === 'text' ? (
              // TEXT MODE
              <div>
                <label className="input-label">Content to Analyze</label>
                <textarea 
                  className="text-area" 
                  placeholder="Paste your report, article, or raw text here..."
                  value={input}
                  onChange={(e) => setInput(e.target.value)}
                />
              </div>
            ) : (
              // AUDIO MODE
              <div>
                <label className="input-label">1. Upload Recording</label>
                <div 
                  className="upload-zone" 
                  onClick={() => document.getElementById('hiddenFile').click()}
                  style={{ borderColor: file ? '#2563eb' : '#cbd5e1', background: file ? '#eff6ff' : '#f8fafc' }}
                >
                  <input 
                    type="file" 
                    id="hiddenFile" 
                    hidden 
                    accept="audio/*"
                    onChange={(e) => setFile(e.target.files[0])}
                  />
                  <span className="upload-icon">{file ? '✅' : '☁️'}</span>
                  <div className="upload-text">
                    {file ? file.name : "Click to Upload Audio"}
                  </div>
                  <div className="upload-subtext">MP3, WAV, M4A supported</div>
                </div>

                <label className="input-label">2. Instructions (Optional)</label>
                <input 
                  type="text" 
                  className="prompt-input"
                  placeholder="e.g. 'Transcribe this' or 'Summarize the main points'"
                  value={prompt}
                  onChange={(e) => setPrompt(e.target.value)}
                />
              </div>
            )}

            <div style={{ marginTop: '20px' }}>
              <button 
                className="btn-primary"
                onClick={handleRun}
                disabled={loading || (activeTab==='text' && !input) || (activeTab==='audio' && !file)}
              >
                {loading ? "Processing..." : "Get Started"}
              </button>
            </div>
          </div>
        </div>

        {/* Results */}
        {response && (
          <div className="result-section">
            <h3 style={{marginTop:0}}>Analysis Report</h3>
            <div className="markdown-body">
              <pre style={{whiteSpace: 'pre-wrap', fontFamily: 'inherit'}}>
                {cleanText(response)}
              </pre>
            </div>
          </div>
        )}

      </div>
    </>
  );
}

export default App;