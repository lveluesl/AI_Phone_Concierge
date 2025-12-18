import React, { useState } from 'react';
import { useNavigate, useLocation } from 'react-router-dom';
import { voiceAgentRpc } from '../api/voiceAgentRpc';

const AIAgentProSubscription: React.FC = () => {
  const navigate = useNavigate();
  const location = useLocation();
  const [selectedPlan, setSelectedPlan] = useState<
    'pro-monthly' | 'pro-annual'
  >('pro-monthly');
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const plans = [
    {
      id: 'pro-monthly',
      name: 'PRO',
      price: '$9.99',
      period: '/month',
      description: 'Premium features for power users',
      features: [
        'Advanced analytics',
        'Priority support',
        'Custom integrations',
        'Unlimited accounts',
        'Advanced reporting',
        'API access',
        'Team collaboration',
        'Data export',
      ],
    },
    {
      id: 'pro-annual',
      name: 'PRO (Annual)',
      price: '$99.99',
      period: '/year',
      description: 'Save $20 with annual billing',
      features: [
        'All PRO features',
        'Save $20 per year',
        'Advanced analytics',
        'Priority support',
        'Custom integrations',
        'Unlimited accounts',
        'Advanced reporting',
        'API access',
      ],
    },
  ];

  const handleSubscribe = async () => {
    setIsLoading(true);
    setError(null);

    try {
      // Call backend API to create PRO subscription checkout session
      const planType = selectedPlan === 'pro-monthly' ? 'monthly' : 'annual';
      const response = await voiceAgentRpc.createProSubscription(planType);
      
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
      
      if (errorMessage.includes('already has PRO')) {
        setError('You already have a PRO subscription.');
      } else if (errorMessage.includes('Unauthenticated') || errorMessage.includes('auth token')) {
        setError('Please log in again to continue.');
      } else {
        setError(errorMessage);
      }
    } finally {
      setIsLoading(false);
    }
  };

  const handleBackToActivation = () => {
    // Get return path from navigation state, fallback to activation page
    const returnTo = location.state?.from || '/voice-agent';
    navigate(returnTo);
  };

  const handleGoToDashboard = () => {
    // Get return path from navigation state, fallback to dashboard
    const returnTo = location.state?.from || '/voice-agent-main';
    navigate(returnTo);
  };

  return (
    <div className="min-h-screen bg-gradient-to-br from-[#f9f7f4] to-[#f5f2ed]">
      <div className="container mx-auto px-4 py-16 bg-transparent">
        <div className="max-w-4xl mx-auto">
          {/* Header */}
          <div className="text-center mb-16">
            <button
              onClick={handleBackToActivation}
              className="inline-flex items-center text-[#E5A303] hover:text-[#d49402] mb-8 transition-colors"
            >
              <svg
                className="w-5 h-5 mr-2"
                fill="none"
                stroke="currentColor"
                viewBox="0 0 24 24"
              >
                <path
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  strokeWidth={2}
                  d="M15 19l-7-7 7-7"
                />
              </svg>
              Back
            </button>
            <h1 className="text-5xl font-bold text-[#3b3b3b] mb-6">
              Upgrade to PRO
            </h1>
            <p className="text-xl text-[#a5a5a5] max-w-2xl mx-auto">
              PRO subscription required to access Voice Agent features
            </p>
          </div>

          {/* PRO Plans Grid */}
          <div className="grid md:grid-cols-2 gap-8 mb-16">
            {plans.map((plan) => (
              <div
                key={plan.id}
                className={`bg-white rounded-2xl p-8 shadow-lg border-2 transition-all cursor-pointer ${
                  selectedPlan === plan.id
                    ? 'border-[#E5A303]'
                    : 'border-[#e0ddcc] hover:border-[#E5A303]'
                }`}
                onClick={() => setSelectedPlan(plan.id as any)}
              >
                <div className="text-center mb-6">
                  {plan.id === 'pro-annual' && (
                    <div className="inline-block bg-[#E5A303] text-white px-4 py-1 rounded-full text-sm font-semibold mb-4">
                      Best Value
                    </div>
                  )}
                  <h2 className="text-3xl font-bold text-[#3b3b3b] mb-2">
                    {plan.name}
                  </h2>
                  <p className="text-[#a5a5a5] mb-4">{plan.description}</p>
                  <div className="text-4xl font-bold text-[#3b3b3b] mb-1">
                    {plan.price}
                  </div>
                  <div className="text-[#a5a5a5]">{plan.period}</div>
                </div>

                <ul className="space-y-3 mb-6">
                  {plan.features.map((feature, index) => (
                    <li key={index} className="flex items-start space-x-2">
                      <div className="w-5 h-5 bg-[#E5A303] rounded-full flex items-center justify-center flex-shrink-0 mt-0.5">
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
                      <span className="text-[#3b3b3b]">{feature}</span>
                    </li>
                  ))}
                </ul>

                {selectedPlan === plan.id && (
                  <div className="text-center">
                    <div className="inline-flex items-center text-[#E5A303] font-semibold">
                      <svg
                        className="w-5 h-5 mr-1"
                        fill="currentColor"
                        viewBox="0 0 20 20"
                      >
                        <path
                          fillRule="evenodd"
                          d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z"
                          clipRule="evenodd"
                        />
                      </svg>
                      Selected
                    </div>
                  </div>
                )}
              </div>
            ))}
          </div>

          {/* Error Display */}
          {error && (
            <div className="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded-lg text-center mb-6">
              {error}
            </div>
          )}

          {/* Subscribe Button */}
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
                'Subscribe to PRO'
              )}
            </button>
            <div>
              <button
                onClick={() => navigate('/voice-agent', {
                  state: { skipProCheck: true }
                })}
                className="text-[#a5a5a5] hover:text-[#E5A303] text-sm underline"
              >
                Skip for now
              </button>
            </div>
          </div>

          {/* Additional Info */}
          <div className="mt-8 text-center text-[#a5a5a5]">
            <p className="mb-2">
              After subscribing to PRO, you can add Voice Agent features
            </p>
            <p className="text-sm">
              Billing starts immediately. Cancel anytime.
            </p>
          </div>
        </div>
      </div>
    </div>
  );
};

export default AIAgentProSubscription;
