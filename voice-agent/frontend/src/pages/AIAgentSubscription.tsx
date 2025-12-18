import React, { useState, useEffect } from 'react';
import { useNavigate, useLocation } from 'react-router-dom';
import { voiceAgentRpc, CheckProStatusResponse } from '../api/voiceAgentRpc';

const AIAgentSubscription: React.FC = () => {
  const navigate = useNavigate();
  const location = useLocation();
  const [selectedPlan, setSelectedPlan] = useState<
    'voice-agent-monthly' | 'voice-agent-annual'
  >('voice-agent-monthly');
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    // No loading state needed
  }, []);

  const plans = [
    {
      id: 'voice-agent-monthly',
      type: 'MONTHLY',
      name: 'Voice Agent',
      price: '$0.25 per month',
      description: 'Base monthly fee + $0.02/minute usage',
    },
    {
      id: 'voice-agent-annual',
      type: 'ANNUAL',
      name: 'Voice Agent (Best Value)',
      price: '$2.50 per year',
      description: 'Save $0.50/year + $0.02/minute usage',
    },
  ];

  const handleSubscribe = async () => {
    setIsLoading(true);
    setError(null);

    try {
      // Call backend API to create Voice Agent subscription checkout session
      const planType = selectedPlan === 'voice-agent-monthly' ? 'monthly' : 'annual';
      const response = await voiceAgentRpc.createVoiceAgentSubscription(planType);
      
      // Redirect to Stripe checkout
      if (response.checkoutUrl) {
        window.location.href = response.checkoutUrl;
      } else {
        setError('Failed to create checkout session');
      }
    } catch (err: any) {
      console.error('Subscription error:', err);
      const errorMessage =
        err?.error?.message ||
        err?.response?.data?.error?.message ||
        err?.message ||
        'Failed to create subscription. Please try again.';
      
      // Commented out PRO subscription check - allow all users to subscribe
      // if (errorMessage.includes('PRO subscription required')) {
      //   setError('You need a PRO subscription first. Please upgrade to PRO.');
      // } else if (errorMessage.includes('already active')) {
      if (errorMessage.includes('already active')) {
        setError('You already have an active Voice Agent subscription.');
      } else if (errorMessage.includes('Unauthenticated') || errorMessage.includes('auth token')) {
        setError('Please log in again to continue.');
      } else {
        setError(errorMessage);
      }
    } finally {
      setIsLoading(false);
    }
  };

  const handleGoToDashboard = () => {
    // Get return path from navigation state, fallback to dashboard
    const returnTo = location.state?.from || '/voice-agent-main';
    navigate(returnTo);
  };

  return (
    <div className="min-h-screen bg-gradient-to-br from-[#f9f7f4] to-[#f5f2ed]">
      <div className="container mx-auto px-4 py-16 bg-transparent">
        <div className="max-w-6xl mx-auto">
          {/* Header */}
          <div className="text-center mb-16">
            <h1 className="text-5xl font-bold text-[#3b3b3b] mb-6">
              Voice Agent Subscription
            </h1>
            <p className="text-xl text-[#a5a5a5] max-w-2xl mx-auto">
              Subscribe to Voice Agent and start handling calls with AI
            </p>
          </div>

          {/* Pricing Cards */}
          <div className="grid md:grid-cols-2 gap-6 mb-16">
            {plans.map((plan) => (
              <div
                key={plan.id}
                className={`bg-gray-100 rounded-lg p-6 transition-all duration-300 cursor-pointer ${
                  selectedPlan === plan.id
                    ? 'border-2 border-[#E5A303]'
                    : 'border border-gray-200 hover:border-gray-300'
                }`}
                onClick={() => setSelectedPlan(plan.id as any)}
              >
                <div className="text-center">
                  <div className="text-sm text-gray-500 uppercase mb-2">
                    {plan.type}
                  </div>
                  <div className="text-2xl font-bold text-black mb-2">
                    {plan.name}
                  </div>
                  <div className="text-black">{plan.price}</div>
                  <div className="text-sm text-gray-600 mt-2">
                    {plan.description}
                  </div>
                </div>
              </div>
            ))}
          </div>

          {/* Error Display */}
          {error && (
            <div className="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded-lg text-center mb-6">
              {error}
            </div>
          )}

          {/* Action Buttons */}
          <div className="text-center space-y-4">
            <button
              onClick={handleSubscribe}
              disabled={isLoading}
              className="bg-[#E5A303] hover:bg-[#d49402] disabled:bg-[#a5a5a5] disabled:cursor-not-allowed text-white font-bold py-4 px-12 rounded-full text-xl transition-all duration-300 transform hover:scale-105 shadow-lg disabled:transform-none"
            >
              {isLoading ? (
                <div className="flex items-center justify-center space-x-2">
                  <div className="w-5 h-5 border-2 border-white border-t-transparent rounded-full animate-spin"></div>
                  <span>Processing...</span>
                </div>
              ) : (
                `Subscribe to ${plans.find((p) => p.id === selectedPlan)?.name}`
              )}
            </button>
          </div>

          {/* Additional Info */}
          <div className="mt-16 bg-white rounded-2xl p-8 shadow-lg border border-[#e0ddcc]">
            <h3 className="text-2xl font-semibold text-[#3b3b3b] mb-6 text-center">
              Why Choose Our AI Voice Agents?
            </h3>
            <div className="grid md:grid-cols-2 gap-8">
              <div className="space-y-4">
                <div className="flex items-start space-x-3">
                  <div className="w-6 h-6 bg-[#E5A303] rounded-full flex items-center justify-center flex-shrink-0 mt-1">
                    <svg
                      className="w-3 h-3 text-white"
                      fill="currentColor"
                      viewBox="0 0 20 20"
                    >
                      <path
                        fillRule="evenodd"
                        d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z"
                        clipRule="evenodd"
                      />
                    </svg>
                  </div>
                  <div>
                    <h4 className="font-semibold text-[#3b3b3b]">
                      No Setup Fees
                    </h4>
                    <p className="text-[#a5a5a5] text-sm">
                      Start immediately with no additional costs
                    </p>
                  </div>
                </div>
                <div className="flex items-start space-x-3">
                  <div className="w-6 h-6 bg-[#E5A303] rounded-full flex items-center justify-center flex-shrink-0 mt-1">
                    <svg
                      className="w-3 h-3 text-white"
                      fill="currentColor"
                      viewBox="0 0 20 20"
                    >
                      <path
                        fillRule="evenodd"
                        d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z"
                        clipRule="evenodd"
                      />
                    </svg>
                  </div>
                  <div>
                    <h4 className="font-semibold text-[#3b3b3b]">
                      Cancel Anytime
                    </h4>
                    <p className="text-[#a5a5a5] text-sm">
                      No long-term contracts or commitments
                    </p>
                  </div>
                </div>
              </div>
              <div className="space-y-4">
                <div className="flex items-start space-x-3">
                  <div className="w-6 h-6 bg-[#E5A303] rounded-full flex items-center justify-center flex-shrink-0 mt-1">
                    <svg
                      className="w-3 h-3 text-white"
                      fill="currentColor"
                      viewBox="0 0 20 20"
                    >
                      <path
                        fillRule="evenodd"
                        d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z"
                        clipRule="evenodd"
                      />
                    </svg>
                  </div>
                  <div>
                    <h4 className="font-semibold text-[#3b3b3b]">
                      24/7 Support
                    </h4>
                    <p className="text-[#a5a5a5] text-sm">
                      Get help whenever you need it
                    </p>
                  </div>
                </div>
                <div className="flex items-start space-x-3">
                  <div className="w-6 h-6 bg-[#E5A303] rounded-full flex items-center justify-center flex-shrink-0 mt-1">
                    <svg
                      className="w-3 h-3 text-white"
                      fill="currentColor"
                      viewBox="0 0 20 20"
                    >
                      <path
                        fillRule="evenodd"
                        d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z"
                        clipRule="evenodd"
                      />
                    </svg>
                  </div>
                  <div>
                    <h4 className="font-semibold text-[#3b3b3b]">
                      Secure & Reliable
                    </h4>
                    <p className="text-[#a5a5a5] text-sm">
                      Enterprise-grade security and uptime
                    </p>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};

export default AIAgentSubscription;
