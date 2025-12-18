import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';

const PasswordProtection: React.FC = () => {
  const navigate = useNavigate();
  const [password, setPassword] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(false);

  // Password for demo access - configurable via environment variable
  // Set REACT_APP_DEMO_PASSWORD in .env file to override default
  const DEMO_PASSWORD = process.env.REACT_APP_DEMO_PASSWORD || 'voiceagent2024';

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setIsLoading(true);
    setError(null);

    // Simulate a small delay for better UX
    await new Promise((resolve) => setTimeout(resolve, 300));

    if (password === DEMO_PASSWORD) {
      // Store access token in sessionStorage (cleared when browser closes)
      sessionStorage.setItem('siteAccessGranted', 'true');
      // Redirect to register/login page
      navigate('/register');
    } else {
      setError('Incorrect password. Please try again.');
      setPassword('');
    }

    setIsLoading(false);
  };

  return (
    <div className="min-h-screen bg-gradient-to-br from-[#2a2a2a] to-[#1a1a1a] flex items-center justify-center">
      <div className="max-w-md w-full mx-4">
        {/* Header */}
        <div className="text-center mb-8">
          <div className="w-20 h-20 bg-[#E5A303] rounded-full flex items-center justify-center mx-auto mb-6">
            <svg
              className="w-10 h-10 text-white"
              fill="none"
              stroke="currentColor"
              viewBox="0 0 24 24"
            >
              <path
                strokeLinecap="round"
                strokeLinejoin="round"
                strokeWidth={2}
                d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z"
              />
            </svg>
          </div>
          <h1 className="text-4xl font-bold text-white mb-2">
            Protected Access
          </h1>
          <p className="text-lg text-gray-400">
            Enter password to access Voice Agent Demo
          </p>
        </div>

        {/* Password Form */}
        <div className="bg-[#2d2d2d] rounded-2xl p-8 shadow-2xl border border-[#3d3d3d]">
          <form onSubmit={handleSubmit} className="space-y-6">
            <div>
              <label
                htmlFor="password"
                className="block text-sm font-medium text-gray-300 mb-2"
              >
                Access Password
              </label>
              <input
                type="password"
                id="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="Enter access password"
                className="w-full px-4 py-3 bg-[#1a1a1a] border border-[#3d3d3d] rounded-lg focus:ring-2 focus:ring-[#E5A303] focus:border-transparent outline-none text-white placeholder-gray-500"
                required
                autoFocus
              />
            </div>

            {error && (
              <div className="bg-red-900/30 border border-red-500 text-red-300 px-4 py-3 rounded-lg text-sm">
                {error}
              </div>
            )}

            <button
              type="submit"
              disabled={isLoading || !password}
              className="w-full bg-[#E5A303] hover:bg-[#d49402] disabled:bg-[#5a5a5a] text-white font-bold py-3 px-6 rounded-lg transition-all duration-300 transform hover:scale-105 disabled:transform-none disabled:cursor-not-allowed shadow-lg"
            >
              {isLoading ? (
                <div className="flex items-center justify-center space-x-2">
                  <div className="w-5 h-5 border-2 border-white border-t-transparent rounded-full animate-spin"></div>
                  <span>Verifying...</span>
                </div>
              ) : (
                'Access Demo'
              )}
            </button>
          </form>

          <div className="mt-6 pt-6 border-t border-[#3d3d3d]">
            <p className="text-xs text-gray-500 text-center">
              🔒 This is a protected demo environment
            </p>
          </div>
        </div>

        {/* Info Box */}
        <div className="mt-6 bg-[#2d2d2d] rounded-lg p-4 border border-[#3d3d3d]">
          <p className="text-sm text-gray-400 text-center">
            💡 <strong className="text-white">Need Access?</strong> Contact us
            for the password!
          </p>
        </div>
      </div>
    </div>
  );
};

export default PasswordProtection;
