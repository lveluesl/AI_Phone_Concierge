import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import axiosInstance from '../api/axiosInstance';

const Register: React.FC = () => {
  const navigate = useNavigate();
  const [email, setEmail] = useState('');
  const [code, setCode] = useState('');
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [codeSent, setCodeSent] = useState(false);

  const handleQuickLogin = async () => {
    setIsLoading(true);
    setError(null);

    try {
      // Use the test bypass for demo purposes
      const testEmail = 'e2e-do-not-delete@financesavi.com';
      const testCode = '123456';

      // Call login endpoint with test credentials
      const response = await axiosInstance.post('/rpc', {
        method: 'loginByEmailVerification',
        params: {
          email: testEmail,
          code: testCode,
          authenticationMethod: 'EMAIL_CODE',
        },
      });

      if (response.data.error) {
        throw new Error(response.data.error.message);
      }

      const { token, userId } = response.data.result;

      // Store token in localStorage
      localStorage.setItem('authToken', token);
      localStorage.setItem('userId', userId);

      // Set Authorization header for future requests
      axiosInstance.defaults.headers.common[
        'Authorization'
      ] = `Bearer ${token}`;

      // Redirect to voice agent activation page
      navigate('/voice-agent');
    } catch (err) {
      console.error('Login error:', err);
      setError(err instanceof Error ? err.message : 'Login failed');
    } finally {
      setIsLoading(false);
    }
  };

  const handleSendCode = async (e: React.FormEvent) => {
    e.preventDefault();
    setIsLoading(true);
    setError(null);

    try {
      // Step 1: Send login code to email
      const sendCodeResponse = await axiosInstance.post('/rpc', {
        method: 'sendLoginCodeEmail',
        params: {
          email: email,
          loginCodeType: 'SHORT_LIVED', // 6-digit code, expires in 10 minutes
          emailType: 'LOGIN_CODE', // Send code in email
        },
      });

      if (sendCodeResponse.data.error) {
        throw new Error(sendCodeResponse.data.error.message);
      }

      // Show code input form
      setCodeSent(true);
    } catch (err) {
      console.error('Send code error:', err);
      setError(err instanceof Error ? err.message : 'Failed to send code');
    } finally {
      setIsLoading(false);
    }
  };

  const handleVerifyCode = async (e: React.FormEvent) => {
    e.preventDefault();
    setIsLoading(true);
    setError(null);

    try {
      // Step 2: Verify code and login
      const loginResponse = await axiosInstance.post('/rpc', {
        method: 'loginByEmailVerification',
        params: {
          email: email,
          code: code,
          authenticationMethod: 'EMAIL_CODE',
        },
      });

      if (loginResponse.data.error) {
        throw new Error(loginResponse.data.error.message);
      }

      const { token, userId } = loginResponse.data.result;

      // Store token in localStorage
      localStorage.setItem('authToken', token);
      localStorage.setItem('userId', userId);

      // Set Authorization header for future requests
      axiosInstance.defaults.headers.common[
        'Authorization'
      ] = `Bearer ${token}`;

      // Redirect to voice agent activation page
      navigate('/voice-agent');
    } catch (err) {
      console.error('Verification error:', err);
      setError(err instanceof Error ? err.message : 'Invalid code');
    } finally {
      setIsLoading(false);
    }
  };

  const handleResendCode = async () => {
    setCode('');
    setCodeSent(false);
  };

  return (
    <div className="min-h-screen bg-gradient-to-br from-[#f9f7f4] to-[#f5f2ed] flex items-center justify-center">
      <div className="max-w-md w-full mx-4">
        {/* Header */}
        <div className="text-center mb-8">
          <h1 className="text-4xl font-bold text-[#3b3b3b] mb-2">
            Welcome to Voice Agent
          </h1>
          <p className="text-lg text-[#a5a5a5]">
            Sign in to get started with your AI voice assistant
          </p>
        </div>

        {/* Login Card */}
        <div className="bg-white rounded-2xl p-8 shadow-lg border border-[#e0ddcc]">
          {/* Quick Demo Login */}
          <div className="mb-6">
            <button
              onClick={handleQuickLogin}
              disabled={isLoading}
              className="w-full bg-[#E5A303] hover:bg-[#d49402] disabled:bg-[#a5a5a5] text-white font-bold py-4 px-6 rounded-lg transition-all duration-300 transform hover:scale-105 disabled:transform-none"
            >
              {isLoading ? (
                <div className="flex items-center justify-center space-x-2">
                  <div className="w-5 h-5 border-2 border-white border-t-transparent rounded-full animate-spin"></div>
                  <span>Logging in...</span>
                </div>
              ) : (
                '🚀 Quick Demo Login'
              )}
            </button>
            <p className="text-xs text-[#a5a5a5] text-center mt-2">
              Use test account for instant access
            </p>
          </div>

          <div className="relative mb-6">
            <div className="absolute inset-0 flex items-center">
              <div className="w-full border-t border-[#e0ddcc]"></div>
            </div>
            <div className="relative flex justify-center text-sm">
              <span className="px-2 bg-white text-[#a5a5a5]">
                Or sign in with email
              </span>
            </div>
          </div>

          {/* Email Form - Step 1: Enter Email */}
          {!codeSent ? (
            <form onSubmit={handleSendCode} className="space-y-4">
              <div>
                <label
                  htmlFor="email"
                  className="block text-sm font-medium text-[#3b3b3b] mb-2"
                >
                  Email Address
                </label>
                <input
                  type="email"
                  id="email"
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  placeholder="you@example.com"
                  className="w-full px-4 py-3 border border-[#e0ddcc] rounded-lg focus:ring-2 focus:ring-[#E5A303] focus:border-transparent outline-none text-[#3b3b3b]"
                  required
                />
              </div>

              {error && (
                <div className="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded-lg text-sm">
                  {error}
                </div>
              )}

              <button
                type="submit"
                disabled={isLoading || !email}
                className="w-full bg-[#3b3b3b] hover:bg-[#2a2a2a] disabled:bg-[#a5a5a5] text-white font-semibold py-3 px-6 rounded-lg transition-colors disabled:cursor-not-allowed"
              >
                {isLoading ? 'Sending code...' : 'Send Verification Code'}
              </button>
            </form>
          ) : (
            /* Step 2: Enter Verification Code */
            <form onSubmit={handleVerifyCode} className="space-y-4">
              <div>
                <label
                  htmlFor="code"
                  className="block text-sm font-medium text-[#3b3b3b] mb-2"
                >
                  Verification Code
                </label>
                <input
                  type="text"
                  id="code"
                  value={code}
                  onChange={(e) => setCode(e.target.value)}
                  placeholder="Enter 6-digit code"
                  maxLength={6}
                  className="w-full px-4 py-3 border border-[#e0ddcc] rounded-lg focus:ring-2 focus:ring-[#E5A303] focus:border-transparent outline-none text-[#3b3b3b] text-center text-2xl tracking-widest"
                  required
                />
                <p className="text-sm text-[#a5a5a5] mt-2">
                  Code sent to {email}{' '}
                  <button
                    type="button"
                    onClick={handleResendCode}
                    className="text-[#E5A303] hover:underline"
                  >
                    Change
                  </button>
                </p>
                <p className="text-xs text-[#a5a5a5] mt-1">
                  💡 Check backend logs for the code in development mode
                </p>
              </div>

              {error && (
                <div className="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded-lg text-sm">
                  {error}
                </div>
              )}

              <button
                type="submit"
                disabled={isLoading || code.length !== 6}
                className="w-full bg-[#3b3b3b] hover:bg-[#2a2a2a] disabled:bg-[#a5a5a5] text-white font-semibold py-3 px-6 rounded-lg transition-colors disabled:cursor-not-allowed"
              >
                {isLoading ? 'Verifying...' : 'Verify & Continue'}
              </button>

              <button
                type="button"
                onClick={handleResendCode}
                className="w-full text-[#a5a5a5] hover:text-[#E5A303] text-sm underline"
              >
                Resend Code
              </button>
            </form>
          )}

          <p className="text-xs text-[#a5a5a5] text-center mt-6">
            By continuing, you agree to our Terms of Service and Privacy Policy
          </p>

          {/* Subscription Links */}
          <div className="mt-6 pt-6 border-t border-[#e0ddcc]">
            <p className="text-sm text-[#a5a5a5] text-center mb-3">
              New to Voice Agent? Check out our plans:
            </p>
            <div className="flex gap-3">
              <button
                onClick={() => navigate('/ai-agent-pro-subscription', {
                  state: { from: '/register' }
                })}
                className="flex-1 bg-[#E5A303] hover:bg-[#d49402] text-white font-semibold py-2 px-4 rounded-lg transition-colors text-sm"
              >
                View PRO Plans
              </button>
              <button
                onClick={() => navigate('/ai-agent-subscription', {
                  state: { from: '/register' }
                })}
                className="flex-1 bg-[#3b3b3b] hover:bg-[#2a2a2a] text-white font-semibold py-2 px-4 rounded-lg transition-colors text-sm"
              >
                View Voice Agent Plans
              </button>
            </div>
          </div>
        </div>

        {/* Info Box */}
        <div className="mt-6 bg-[#f8f3e0] rounded-lg p-4 text-center">
          <p className="text-sm text-[#3b3b3b]">
            💡 <strong>Demo Mode:</strong> Use Quick Demo Login for instant
            access to all features
          </p>
        </div>
      </div>
    </div>
  );
};

export default Register;
