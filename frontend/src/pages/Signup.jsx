import { useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { useAuth } from "../context/AuthContext";
import {
  BarChart3,
  User,
  Mail,
  Lock,
  UserPlus
} from "lucide-react";

function Signup() {
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [message, setMessage] = useState("");
  const [loading, setLoading] = useState(false);

  const { signup } = useAuth();
  const navigate = useNavigate();

  async function handleSubmit(e) {
    e.preventDefault();
    setMessage("");

    if (loading) return;

    if (!name.trim()) {
      setMessage("Please enter your full name.");
      return;
    }

    if (password.length < 8) {
      setMessage("Password must contain at least 8 characters.");
      return;
    }

    try {
      setLoading(true);

      await signup(
        name.trim(),
        email.trim().toLowerCase(),
        password
      );

      navigate("/login", {
        replace: true,
        state: {
          message: "Account created successfully! Please sign in."
        }
      });

    } catch (error) {
      setMessage(
        error.response?.data?.error ||
        "Signup failed. Please try again."
      );
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="auth-page">
      <div className="auth-card">
        <Link to="/" className="auth-logo">
          <BarChart3 size={32} />
          PulsePoll
        </Link>

        <h1>Create an account</h1>
        <p>Start creating and sharing your polls.</p>

        <form onSubmit={handleSubmit}>
          <label htmlFor="signup-name">
            Full name
          </label>

          <div className="input-group">
            <User size={19} />
            <input
              id="signup-name"
              type="text"
              placeholder="Enter your full name"
              value={name}
              onChange={(e) => setName(e.target.value)}
              autoComplete="name"
              required
            />
          </div>

          <label htmlFor="signup-email">
            Email address
          </label>

          <div className="input-group">
            <Mail size={19} />
            <input
              id="signup-email"
              type="email"
              placeholder="Enter your email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              autoComplete="email"
              required
            />
          </div>

          <label htmlFor="signup-password">
            Password
          </label>

          <div className="input-group">
            <Lock size={19} />
            <input
              id="signup-password"
              type="password"
              placeholder="Minimum 8 characters"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              autoComplete="new-password"
              minLength={8}
              required
            />
          </div>

          <button
            className="auth-btn"
            type="submit"
            disabled={loading}
          >
            <UserPlus size={19} />

            {loading
              ? "Creating Account..."
              : "Create Account"}
          </button>

          {message && (
            <p className="auth-message" role="status">
              {message}
            </p>
          )}
        </form>

        <div className="auth-bottom">
          Already have an account?{" "}
          <Link to="/login">Sign in</Link>
        </div>

        <Link to="/" className="back-home">
          Back to home
        </Link>
      </div>
    </div>
  );
}

export default Signup;