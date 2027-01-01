import { useEffect, useState } from "react";
import { Link, useParams } from "react-router-dom";
import { BarChart3, CheckCircle2, Radio } from "lucide-react";

const API_URL = `${import.meta.env.VITE_API_URL}/api`;
const WS_URL = import.meta.env.VITE_WS_URL;

function PublicPoll() {
  const { id } = useParams();

  const [poll, setPoll] = useState(null);
  const [selectedOption, setSelectedOption] = useState("");
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);
  const [message, setMessage] = useState("");
  const [connected, setConnected] = useState(false);

  const [hasVoted, setHasVoted] = useState(
    () => localStorage.getItem(`voted_${id}`) === "true"
  );

  async function fetchPoll() {
    try {
      const response = await fetch(
        `${API_URL}/public/polls/${id}`
      );

      const data = await response.json();

      if (!response.ok) {
        throw new Error(data.error || "Poll not found");
      }

      setPoll(data.poll);
    } catch (error) {
      setMessage(error.message);
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    fetchPoll();

    const socket = new WebSocket(
      `${WS_URL}/ws/polls/${id}`
    );

    socket.onopen = () => {
      setConnected(true);
      fetchPoll();
    };

    socket.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data);

        setPoll((previous) => ({
          ...previous,
          ...data,
          id: data.pollId || id
        }));
      } catch (error) {
        console.error("WebSocket message error:", error);
      }
    };

    socket.onclose = () => setConnected(false);
    socket.onerror = () => setConnected(false);

    return () => socket.close();
  }, [id]);

  async function submitVote() {
    if (!selectedOption || hasVoted || submitting) {
      return;
    }

    setSubmitting(true);
    setMessage("");

    try {
      let voterId = localStorage.getItem("pulsepoll_voter_id");

      if (!voterId) {
        voterId = crypto.randomUUID();

        localStorage.setItem(
          "pulsepoll_voter_id",
          voterId
        );
      }

      const response = await fetch(
        `${API_URL}/public/polls/${id}/vote`,
        {
          method: "POST",
          headers: {
            "Content-Type": "application/json"
          },
          body: JSON.stringify({
            optionId: selectedOption,
            voterId: voterId
          })
        }
      );

      const data = await response.json();

      if (!response.ok) {
        if (
          response.status === 409 &&
          data.error?.includes("already voted")
        ) {
          setHasVoted(true);
          localStorage.setItem(`voted_${id}`, "true");
        }

        throw new Error(data.error || "Voting failed");
      }

      localStorage.setItem(`voted_${id}`, "true");
      setHasVoted(true);
      setMessage("Vote submitted successfully!");

      await fetchPoll();
    } catch (error) {
      setMessage(error.message);
    } finally {
      setSubmitting(false);
    }
  }

  if (loading) {
    return (
      <div className="public-poll-page">
        <h2>Loading poll...</h2>
      </div>
    );
  }

  if (!poll) {
    return (
      <div className="public-poll-page">
        <h2>{message || "Poll not found"}</h2>
        <Link to="/">Back to home</Link>
      </div>
    );
  }

  return (
    <div className="public-poll-page">
      <div className="public-poll-card">

        <Link to="/" className="auth-logo">
          <BarChart3 size={32} />
          PulsePoll
        </Link>

        <div className="live-indicator">
          <Radio size={17} />
          {connected ? "LIVE POLL" : "OFFLINE"}
        </div>

        <h1>{poll.question}</h1>

        <p className="public-description">
          {hasVoted
            ? "Thank you for participating!"
            : "Select your preferred option below."}
        </p>

        {!hasVoted && poll.isActive && (
          <div className="voting-options">

            {poll.options.map((option) => (
              <button
                key={option.id}
                type="button"
                className={
                  selectedOption === option.id
                    ? "voting-option selected"
                    : "voting-option"
                }
                onClick={() =>
                  setSelectedOption(option.id)
                }
              >
                {option.text}

                {selectedOption === option.id && (
                  <CheckCircle2 size={21} />
                )}
              </button>
            ))}

            <button
              className="auth-btn"
              onClick={submitVote}
              disabled={!selectedOption || submitting}
            >
              {submitting ? "Submitting..." : "Submit Vote"}
            </button>

          </div>
        )}

        {hasVoted && (
          <div className="vote-success">
            <CheckCircle2 size={22} />
            You have voted in this poll.
          </div>
        )}

        {!poll.isActive && (
          <p className="auth-message">
            This poll is closed.
          </p>
        )}

        {message && (
          <p className="auth-message" role="status">
            {message}
          </p>
        )}

        <div className="live-results">
          <h2>Live Results</h2>

          {poll.options.map((option) => {
            const percentage = poll.totalVotes
              ? Math.round(
                  (option.votes / poll.totalVotes) * 100
                )
              : 0;

            return (
              <div className="public-result" key={option.id}>

                <div className="public-result-header">
                  <span>{option.text}</span>
                  <span>
                    {option.votes} votes ({percentage}%)
                  </span>
                </div>

                <div className="public-progress">
                  <div
                    className="public-progress-fill"
                    style={{ width: `${percentage}%` }}
                  />
                </div>

              </div>
            );
          })}

          <p className="total-votes">
            Total votes: {poll.totalVotes}
          </p>
        </div>

        <Link to="/" className="back-home">
          Powered by PulsePoll
        </Link>

      </div>
    </div>
  );
}

export default PublicPoll;