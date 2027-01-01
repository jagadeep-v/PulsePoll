import { useState, useEffect, useCallback } from "react";
import { Link, useNavigate } from "react-router-dom";
import {
  BarChart3,
  Plus,
  Trash2,
  ClipboardList,
  Activity,
  Users,
  LogOut,
  Share2,
  RefreshCw
} from "lucide-react";

const API_URL =
  import.meta.env.VITE_API_URL || "http://localhost:8081";

function Dashboard() {
  const navigate = useNavigate();

  const [question, setQuestion] = useState("");
  const [options, setOptions] = useState(["", ""]);
  const [polls, setPolls] = useState([]);
  const [message, setMessage] = useState("");
  const [pollMessage, setPollMessage] = useState("");
  const [loading, setLoading] = useState(true);
  const [creating, setCreating] = useState(false);
  const [deleting, setDeleting] = useState(null);

  const logout = useCallback(() => {
    localStorage.removeItem("token");
    localStorage.removeItem("user");
    navigate("/login", { replace: true });
  }, [navigate]);

  const apiRequest = useCallback(async (path, config = {}) => {
    const token = localStorage.getItem("token");

    if (!token) {
      logout();
      throw new Error("Please sign in again.");
    }

    const response = await fetch(`${API_URL}${path}`, {
      ...config,
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${token}`,
        ...config.headers
      }
    });

    if (response.status === 401) {
      logout();
      throw new Error("Session expired. Please sign in again.");
    }

    const data = await response.json();

    if (!response.ok) {
      throw new Error(data.error || "Request failed.");
    }

    return data;
  }, [logout]);

  // Fetch polls from MongoDB
  const fetchPolls = useCallback(async () => {
    setLoading(true);
    setPollMessage("");

    try {
      const data = await apiRequest("/api/polls");
      setPolls(data.polls || []);
    } catch (error) {
      setPollMessage(error.message);
    } finally {
      setLoading(false);
    }
  }, [apiRequest]);

  useEffect(() => {
    fetchPolls();
  }, [fetchPolls]);

  // Keep subscriptions stable when only vote counts change.
  const activePollIds = JSON.stringify(
    polls.filter((poll) => poll.isActive).map((poll) => poll.id).sort()
  );

  useEffect(() => {
    const ids = JSON.parse(activePollIds);
    const connections = new Map();
    const timers = new Map();
    let disposed = false;

    const wsBase = new URL(
      import.meta.env.VITE_WS_URL || API_URL,
      window.location.origin
    );
    wsBase.protocol = ["https:", "wss:"].includes(wsBase.protocol)
      ? "wss:" : "ws:";

    function connect(id) {
      if (disposed) return;
      const url = new URL(`/ws/polls/${encodeURIComponent(id)}`, wsBase);
      const socket = new WebSocket(url);
      connections.set(id, socket);

      socket.onmessage = (event) => {
        if (disposed) return;
        try {
          const update = JSON.parse(event.data);
          if (update.pollId !== id || !Array.isArray(update.options) ||
              typeof update.totalVotes !== "number") return;

          setPolls((previous) => previous.map((poll) => {
            if (poll.id !== id) return poll;
            if (update.totalVotes < (poll.totalVotes || 0)) return poll;
            return {
              ...poll,
              totalVotes: update.totalVotes,
              isActive: update.isActive ?? poll.isActive,
              options: poll.options.map((option) => {
                const latest = update.options.find((item) =>
                  item.id === option.id || item.text === option.text
                );
                return latest ? { ...option, votes: latest.votes } : option;
              })
            };
          }));
        } catch (error) {
          console.error("Invalid poll update:", error);
        }
      };

      socket.onopen = async () => {
        // Catch up on votes missed before connection or during reconnect.
        try {
          const data = await apiRequest("/api/polls");
          if (disposed || connections.get(id) !== socket) return;
          const latest = data.polls?.find((poll) => poll.id === id);
          if (!latest) return;
          setPolls((previous) => previous.map((poll) =>
            poll.id === id && latest.totalVotes >= (poll.totalVotes || 0)
              ? { ...poll, ...latest } : poll
          ));
        } catch (error) {
          console.error("Poll synchronization failed:", error);
        }
      };

      socket.onclose = () => {
        if (!disposed) {
          timers.set(id, window.setTimeout(() => connect(id), 3000));
        }
      };
    }

    ids.forEach(connect);

    return () => {
      disposed = true;
      timers.forEach((timer) => window.clearTimeout(timer));
      connections.forEach((socket) => {
        socket.onclose = null;
        socket.onmessage = null;
        socket.onopen = null;
        socket.close();
      });
    };
  }, [activePollIds, apiRequest]);

  // Add voting option
  function addOption() {
    if (options.length < 10) {
      setOptions([...options, ""]);
    }
  }

  // Remove voting option
  function removeOption(index) {
    if (options.length > 2) {
      setOptions(options.filter((_, i) => i !== index));
    }
  }

  // Update voting option
  function updateOption(index, value) {
    const updatedOptions = [...options];
    updatedOptions[index] = value;
    setOptions(updatedOptions);
  }

  // Create poll using backend API
  async function createPoll(e) {
    e.preventDefault();
    setMessage("");

    const cleanQuestion = question.trim();
    const cleanOptions = options.map((option) => option.trim());

    if (cleanQuestion.length < 5) {
      setMessage("Question must contain at least 5 characters.");
      return;
    }

    if (cleanOptions.some((option) => !option)) {
      setMessage("Please fill in all voting options.");
      return;
    }

    const uniqueOptions = new Set(
      cleanOptions.map((option) => option.toLowerCase())
    );

    if (uniqueOptions.size !== cleanOptions.length) {
      setMessage("Voting options must be unique.");
      return;
    }

    setCreating(true);

    try {
      const data = await apiRequest("/api/polls", {
        method: "POST",
        body: JSON.stringify({
          question: cleanQuestion,
          options: cleanOptions
        })
      });

      setPolls((previous) => [data.poll, ...previous]);

      setQuestion("");
      setOptions(["", ""]);
      setMessage("Poll created successfully!");
    } catch (error) {
      setMessage(error.message);
    } finally {
      setCreating(false);
    }
  }

  // Delete poll using backend API
  async function deletePoll(id) {
    const confirmed = window.confirm(
      "Are you sure you want to delete this poll?"
    );

    if (!confirmed) return;

    setDeleting(id);
    setPollMessage("");

    try {
      await apiRequest(`/api/polls/${id}`, {
        method: "DELETE"
      });

      setPolls((previous) =>
        previous.filter((poll) => poll.id !== id)
      );

      setPollMessage("Poll deleted successfully!");
    } catch (error) {
      setPollMessage(error.message);
    } finally {
      setDeleting(null);
    }
  }

  // Copy public voting link
  async function sharePoll(id) {
    const link = `${window.location.origin}/poll/${id}`;

    try {
      await navigator.clipboard.writeText(link);
      setPollMessage("Poll link copied to clipboard!");
    } catch {
      setPollMessage(`Poll link: ${link}`);
    }
  }

  // Dashboard statistics
  const totalPolls = polls.length;

  const activePolls = polls.filter(
    (poll) => poll.isActive
  ).length;

  const totalVotes = polls.reduce(
    (total, poll) => total + (poll.totalVotes || 0),
    0
  );

  return (
    <div className="dashboard">

      <nav className="navbar">
        <Link to="/" className="logo">
          <BarChart3 size={30} />
          PulsePoll
        </Link>

        <button
          type="button"
          className="logout-btn"
          onClick={logout}
        >
          <LogOut size={18} />
          Logout
        </button>
      </nav>

      <main className="dashboard-content">

        <div className="dashboard-heading">
          <h1>Welcome to PulsePoll</h1>
          <p>Create, manage and share your polls.</p>
        </div>

        <div className="stats-grid">

          <div className="stat-card">
            <ClipboardList size={28} />
            <p>Total Polls</p>
            <h2>{totalPolls}</h2>
          </div>

          <div className="stat-card">
            <Activity size={28} />
            <p>Active Polls</p>
            <h2>{activePolls}</h2>
          </div>

          <div className="stat-card">
            <Users size={28} />
            <p>Total Votes</p>
            <h2>{totalVotes}</h2>
          </div>

        </div>

        <div className="create-poll-card">

          <h2>
            <Plus size={24} />
            Create a New Poll
          </h2>

          <form onSubmit={createPoll}>

            <label htmlFor="poll-question">
              Poll Question
            </label>

            <input
              id="poll-question"
              className="dashboard-input"
              type="text"
              placeholder="What would you like to ask?"
              value={question}
              onChange={(e) => setQuestion(e.target.value)}
              maxLength={300}
              required
            />

            <label>Voting Options</label>

            {options.map((option, index) => (
              <div className="option-input-row" key={index}>

                <input
                  className="dashboard-input"
                  type="text"
                  aria-label={`Option ${index + 1}`}
                  placeholder={`Option ${index + 1}`}
                  value={option}
                  onChange={(e) =>
                    updateOption(index, e.target.value)
                  }
                  maxLength={200}
                  required
                />

                {options.length > 2 && (
                  <button
                    type="button"
                    className="delete-btn"
                    aria-label={`Remove option ${index + 1}`}
                    onClick={() => removeOption(index)}
                  >
                    <Trash2 size={19} />
                  </button>
                )}

              </div>
            ))}

            <button
              type="button"
              className="add-option-btn"
              onClick={addOption}
              disabled={options.length >= 10}
            >
              <Plus size={18} />
              Add Option
            </button>

            <button
              type="submit"
              className="auth-btn"
              disabled={creating}
            >
              {creating ? "Creating Poll..." : "Create Poll"}
            </button>

            {message && (
              <p className="auth-message" role="status">
                {message}
              </p>
            )}

          </form>
        </div>

        <section className="my-polls">

          <div className="poll-section-heading">
            <h2>My Polls</h2>

            <button
              type="button"
              className="poll-action-btn"
              onClick={fetchPolls}
              disabled={loading}
            >
              <RefreshCw size={17} />
              Refresh
            </button>
          </div>

          {pollMessage && (
            <p className="auth-message" role="status">
              {pollMessage}
            </p>
          )}

          {loading ? (
            <div className="empty-polls">
              <p>Loading your polls...</p>
            </div>
          ) : polls.length === 0 ? (
            <div className="empty-polls">
              <ClipboardList size={45} />
              <h3>No polls yet</h3>
              <p>Create your first poll to get started.</p>
            </div>
          ) : (
            <div className="poll-list">

              {polls.map((poll) => (
                <div className="managed-poll" key={poll.id}>

                  <div className="managed-poll-header">

                    <span className={
                      poll.isActive
                        ? "active-status"
                        : "closed-status"
                    }>
                      {poll.isActive ? "Active" : "Closed"}
                    </span>

                    <button
                      type="button"
                      className="delete-btn"
                      aria-label={`Delete ${poll.question}`}
                      onClick={() => deletePoll(poll.id)}
                      disabled={deleting === poll.id}
                    >
                      <Trash2 size={18} />
                    </button>

                  </div>

                  <h3>{poll.question}</h3>

                  {poll.options.map((option) => {
                    const percentage = poll.totalVotes > 0
                      ? Math.round(
                          (option.votes / poll.totalVotes) * 100
                        )
                      : 0;

                    return (
                      <div
                        className="saved-option"
                        key={option.id}
                      >
                        <div className="result-option-header">
                          <span>{option.text}</span>
                          <span>
                            {option.votes} votes ({percentage}%)
                          </span>
                        </div>

                        <div className="result-progress">
                          <div
                            className="result-progress-fill"
                            style={{ width: `${percentage}%` }}
                          />
                        </div>
                      </div>
                    );
                  })}

                  <div className="managed-poll-footer">
                    <span>{poll.totalVotes} votes</span>

                    <span>
                      {new Date(
                        poll.createdAt
                      ).toLocaleDateString()}
                    </span>
                  </div>

                  <div className="poll-actions">

                    <button
                      type="button"
                      className="poll-action-btn"
                      onClick={() => sharePoll(poll.id)}
                    >
                      <Share2 size={17} />
                      Share Poll
                    </button>

                  </div>

                </div>
              ))}

            </div>
          )}

        </section>

      </main>
    </div>
  );
}

export default Dashboard;
