import React, { useEffect } from 'react';
import { useNavigate } from 'react-router-dom';

/**
 * Subscription Cancel Page
 * Shown when user cancels Stripe checkout
 */
const SubscriptionCancel: React.FC = () => {
  const navigate = useNavigate();

  useEffect(() => {
    // Auto-redirect to user profile after 3 seconds
    const timer = setTimeout(() => {
      navigate('/user-profile', { replace: true });
    }, 3000);

    return () => clearTimeout(timer);
  }, [navigate]);

  return (
    <div className="min-h-screen bg-gradient-to-br from-[#f8f3e0] to-[#e8e0c8] flex items-center justify-center p-4">
      <div className="bg-white rounded-2xl shadow-2xl p-8 max-w-md w-full">
        <div className="text-center">
          <div className="mb-6">
            <svg
              className="mx-auto h-16 w-16 text-yellow-500"
              fill="none"
              stroke="currentColor"
              viewBox="0 0 24 24"
            >
              <path
                strokeLinecap="round"
                strokeLinejoin="round"
                strokeWidth={2}
                d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"
              />
            </svg>
          </div>
          <h1 className="text-3xl font-bold text-[#3b3b3b] mb-4">
            Subscription Cancelled
          </h1>
          <p className="text-[#a5a5a5] mb-6">
            Your subscription checkout was cancelled. No charges were made.
          </p>
          <p className="text-sm text-[#a5a5a5] mb-6">
            Redirecting to your profile in 3 seconds...
          </p>
          <button
            onClick={() => navigate('/user-profile', { replace: true })}
            className="w-full px-6 py-3 bg-[#8b7355] hover:bg-[#7a6347] text-white rounded-lg transition-colors font-semibold"
          >
            Go to Profile
          </button>
        </div>
      </div>
    </div>
  );
};

export default SubscriptionCancel;

