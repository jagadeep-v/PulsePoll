import { Link } from "react-router-dom";
import {
  BarChart3,
  Zap,
  ShieldCheck,
  Share2,
  ArrowRight,
  Radio
} from "lucide-react";

function Home() {
  const options = [
    { name: "Python", percentage: 48 },
    { name: "JavaScript", percentage: 28 },
    { name: "Go", percentage: 16 },
    { name: "Java", percentage: 8 }
  ];

  return (
    <div className="home">

      {/* Navigation Bar */}
      <nav className="navbar">
        <div className="logo">
          <BarChart3 size={30} />
          <span>PulsePoll</span>
        </div>

        <div className="nav-actions">
  <Link to="/login" className="login-link">
    Login
  </Link>

  <Link to="/signup" className="signup-link">
    Get Started
  </Link>
</div>
      </nav>

      {/* Hero Section */}
      <section className="hero">

        <div className="hero-content">
          <div className="tag">
            <Radio size={16} />
            REAL-TIME POLLING PLATFORM
          </div>

          <h1>
            Every voice matters.
            <br />
            <span>Every vote counts.</span>
          </h1>

          <p>
            Create engaging polls, share them with your
            audience, and watch results come to life
            in real time.
          </p>

          <Link to="/signup" className="primary-btn">
  Create Your First Poll
  <ArrowRight size={20} />
</Link>

          <div className="hero-note">
            Simple. Secure. Instant.
          </div>
        </div>

        {/* Sample Poll */}
        <div className="poll-card">
          <div className="poll-header">
            <span className="demo-badge">
              SAMPLE POLL
            </span>
            <BarChart3 size={22} />
          </div>

          <h2>
            What's your favourite programming language?
          </h2>

          <p>Example poll results</p>

          {options.map((option) => (
            <div className="poll-option" key={option.name}>
              <div className="option-label">
                <span>{option.name}</span>
                <span>{option.percentage}%</span>
              </div>

              <div className="progress-track">
                <div
                  className="progress-fill"
                  style={{
                    width: `${option.percentage}%`
                  }}
                />
              </div>
            </div>
          ))}

          <div className="poll-footer">
            <span>100 sample votes</span>
            <span>Demo preview</span>
          </div>
        </div>
      </section>

      {/* Features Section */}
      <section className="features" id="features">

        <div className="section-heading">
          <h2>Everything you need to engage</h2>
          <p>
            A smarter way to collect opinions
            and make decisions.
          </p>
        </div>

        <div className="feature-grid">

          <div className="feature-card">
            <Zap size={32} />
            <h3>Real-time Results</h3>
            <p>
              Watch voting results update instantly
              without refreshing your browser.
            </p>
          </div>

          <div className="feature-card">
            <ShieldCheck size={32} />
            <h3>Secure Polling</h3>
            <p>
              Create and manage polls using
              protected user accounts.
            </p>
          </div>

          <div className="feature-card">
            <Share2 size={32} />
            <h3>Easy Sharing</h3>
            <p>
              Share your polls with anyone
              using a unique voting link.
            </p>
          </div>

        </div>
      </section>

      <footer>
        PulsePoll | Real-Time Polling Application
      </footer>

    </div>
  );
}

export default Home;
