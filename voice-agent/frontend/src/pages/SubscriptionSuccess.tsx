import React, { useEffect, useState } from 'react';
import { useNavigate, useSearchParams, useLocation } from 'react-router-dom';
import { voiceAgentRpc } from '../api/voiceAgentRpc';

/**
 * Subscription Success Page
 * Shown when user successfully completes Stripe checkout
 */
const SubscriptionSuccess: React.FC = () => {
  const navigate = useNavigate();
  const location = useLocation();
  const [searchParams] = useSearchParams();
  const [isRefreshing, setIsRefreshing] = useState(true);

  // Determine redirect target based on path
  const isProSubscription = location.pathname.includes('/business/success');
  const redirectPath = isProSubscription 
    ? '/ai-agent-subscription' 
    : '/create-agent';
  const redirectLabel = isProSubscription 
    ? 'Voice Agent Subscription' 
    : 'Create Agent';
  
  // Prepare navigation state for create-agent page
  const createAgentState = isProSubscription 
    ? undefined 
    : { from: 'subscription' };

  useEffect(() => {
    // Refresh user data to get updated subscription status
    const refreshUserData = async () => {
      try {
        await voiceAgentRpc.getCurrentUser();
        setIsRefreshing(false);
      } catch (error) {
        console.error('Failed to refresh user data:', error);
        setIsRefreshing(false);
      }
    };

    refreshUserData();

    // Auto-redirect based on subscription type
    const timer = setTimeout(() => {
      navigate(redirectPath, { 
        replace: true,
        state: createAgentState 
      });
    }, 5000);

    return () => clearTimeout(timer);
  }, [navigate, redirectPath]);

  const sessionId = searchParams.get('session_id');

  return (
    <div className="min-h-screen bg-gradient-to-br from-[#f8f3e0] to-[#e8e0c8] flex items-center justify-center p-4">
      <div className="bg-white rounded-2xl shadow-2xl p-8 max-w-md w-full">
        <div className="text-center">
          <div className="mb-6">
            <svg
              className="mx-auto h-16 w-16 text-green-500"
              fill="none"
              stroke="currentColor"
              viewBox="0 0 24 24"
            >
              <path
                strokeLinecap="round"
                strokeLinejoin="round"
                strokeWidth={2}
                d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z"
              />
            </svg>
          </div>
          <h1 className="text-3xl font-bold text-[#3b3b3b] mb-4">
            Subscription Successful!
          </h1>
          <p className="text-[#a5a5a5] mb-4">
            Thank you for your subscription! Your account has been upgraded.
          </p>
          {sessionId && (
            <p className="text-xs text-[#a5a5a5] mb-6">
              Session ID: {sessionId.substring(0, 20)}...
            </p>
          )}
          {isRefreshing ? (
            <p className="text-sm text-[#a5a5a5] mb-6">
              Updating your account...
            </p>
          ) : (
            <p className="text-sm text-[#a5a5a5] mb-6">
              Redirecting to {redirectLabel.toLowerCase()} in 5 seconds...
            </p>
          )}
          <button
            onClick={() => navigate(redirectPath, { 
              replace: true,
              state: createAgentState 
            })}
            className="w-full px-6 py-3 bg-[#8b7355] hover:bg-[#7a6347] text-white rounded-lg transition-colors font-semibold"
          >
            Go to {redirectLabel}
          </button>
        </div>
      </div>
    </div>
  );
};

export default SubscriptionSuccess;

