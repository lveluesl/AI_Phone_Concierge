import React, { useState } from 'react';
import { useNavigate, useLocation } from 'react-router-dom';
import { voiceAgentRpc } from '../api/voiceAgentRpc';

interface CreateAgentForm {
  agentName: string;
  initialGreeting: string;
}

const CreateAgent: React.FC = () => {
  const navigate = useNavigate();
  const location = useLocation();
  const [formData, setFormData] = useState<CreateAgentForm>({
    agentName: '',
    initialGreeting: '',
  });
  const [isCreating, setIsCreating] = useState(false);
  const [showPhoneModal, setShowPhoneModal] = useState(false);
  const [phoneNumber, setPhoneNumber] = useState('');
  const [error, setError] = useState<string | null>(null);

  const handleInputChange = (
    e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>
  ) => {
    const { name, value } = e.target;
    setFormData((prev) => ({
      ...prev,
      [name]: value,
    }));
  };

  const handleCreateAgent = async (e: React.FormEvent) => {
    e.preventDefault();
    setIsCreating(true);
    setError(null);

    try {
      const createResponse = await voiceAgentRpc.createAgent({
        name: formData.agentName,
        greeting: formData.initialGreeting,
      });

      console.log('Agent created:', createResponse);

      const phoneResponse = await voiceAgentRpc.provisionPhoneNumber(
        createResponse.agent.id
      );

      console.log('Phone number provisioned:', phoneResponse);

      setPhoneNumber(phoneResponse.phoneNumber.e164);
      setIsCreating(false);
      setShowPhoneModal(true);
    } catch (error) {
      console.error('Failed to create agent:', error);

      // Extract detailed error message
      let errorMessage = 'Failed to create agent';
      if (error instanceof Error) {
        errorMessage = error.message;
      }
      // Check if it's an Axios error with response data
      if (typeof error === 'object' && error !== null && 'response' in error) {
        const axiosError = error as any;
        if (axiosError.response?.data?.error?.message) {
          errorMessage = axiosError.response.data.error.message;
        }
      }

      setError(errorMessage);
      setIsCreating(false);
    }
  };

  const handleCopyPhoneNumber = () => {
    navigator.clipboard.writeText(phoneNumber);
    // TODO: Show success toast
  };

  const handleOK = () => {
    setShowPhoneModal(false);
    // Get return path from navigation state
    // If from subscription, always go to dashboard
    // Otherwise use the from path or default to dashboard
    const from = location.state?.from;
    const returnTo = (from === 'subscription' || from === '/ai-agent-subscription') 
      ? '/voice-agent-main' 
      : (from || '/voice-agent-main');
    navigate(returnTo);
  };

  const handleBackToDashboard = () => {
    // Get return path from navigation state
    // If from subscription, always go to dashboard
    // Otherwise use the from path or default to dashboard
    const from = location.state?.from;
    const returnTo = (from === 'subscription' || from === '/ai-agent-subscription') 
      ? '/voice-agent-main' 
      : (from || '/voice-agent-main');
    navigate(returnTo);
  };

  // Determine button text based on where user came from
  const isFromSubscription = location.state?.from === 'subscription' || 
                            location.state?.from === '/ai-agent-subscription';
  const buttonText = isFromSubscription ? 'Go to Dashboard' : 'Go back to Dashboard';

  return (
    <div className="min-h-screen bg-gradient-to-br from-[#f9f7f4] to-[#f5f2ed]">
      <div className="container mx-auto px-4 py-16 bg-transparent">
        <div className="max-w-2xl mx-auto">
          {/* Header */}
          <div className="text-center mb-12">
            {/* Only show back button if NOT from subscription */}
            {!isFromSubscription && (
              <button
                onClick={handleBackToDashboard}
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
                {buttonText}
              </button>
            )}
            <h1 className="text-5xl font-bold text-[#3b3b3b] mb-6">
              Create Your Voice Agent
            </h1>
            <p className="text-xl text-[#a5a5a5]">
              Customize your AI voice agent to match your business needs
            </p>
          </div>

          {/* Form */}
          <div className="bg-white rounded-2xl p-8 shadow-lg border border-[#e0ddcc]">
            <form onSubmit={handleCreateAgent} className="space-y-8">
              {/* Agent Name */}
              <div>
                <label
                  htmlFor="agentName"
                  className="block text-lg font-semibold text-[#3b3b3b] mb-3"
                >
                  Agent Name
                </label>
                <input
                  type="text"
                  id="agentName"
                  name="agentName"
                  value={formData.agentName}
                  onChange={handleInputChange}
                  placeholder="e.g., Sales Assistant, Customer Support Agent"
                  className="w-full px-4 py-3 border border-[#e0ddcc] rounded-lg focus:ring-2 focus:ring-[#E5A303] focus:border-transparent outline-none text-[#3b3b3b] placeholder-[#a5a5a5]"
                  required
                />
                <p className="text-sm text-[#a5a5a5] mt-2">
                  This name will help you identify your agent in the dashboard
                </p>
              </div>

              {/* Initial Greeting */}
              <div>
                <label
                  htmlFor="initialGreeting"
                  className="block text-lg font-semibold text-[#3b3b3b] mb-3"
                >
                  Initial Greeting Message
                </label>
                <textarea
                  id="initialGreeting"
                  name="initialGreeting"
                  value={formData.initialGreeting}
                  onChange={handleInputChange}
                  placeholder="e.g., Hello! Thank you for calling [Your Business Name]. How can I help you today?"
                  rows={4}
                  className="w-full px-4 py-3 border border-[#e0ddcc] rounded-lg focus:ring-2 focus:ring-[#E5A303] focus:border-transparent outline-none text-[#3b3b3b] placeholder-[#a5a5a5] resize-none"
                  required
                />
                <p className="text-sm text-[#a5a5a5] mt-2">
                  This is the first message callers will hear when they call
                  your agent
                </p>
              </div>

              {/* Preview Section */}
              <div className="bg-[#f8f3e0] rounded-lg p-6">
                <h3 className="text-lg font-semibold text-[#3b3b3b] mb-4">
                  Preview
                </h3>
                <div className="space-y-3">
                  <div className="flex items-center space-x-3">
                    <div className="w-3 h-3 bg-green-500 rounded-full"></div>
                    <span className="text-[#3b3b3b] font-medium">
                      Agent: {formData.agentName || 'Your Agent Name'}
                    </span>
                  </div>
                  <div className="ml-6 p-4 bg-white rounded-lg border border-[#e0ddcc]">
                    <p className="text-[#3b3b3b]">
                      {formData.initialGreeting ||
                        'Your greeting message will appear here...'}
                    </p>
                  </div>
                </div>
              </div>

              {/* Error Message */}
              {error && (
                <div className="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded-lg">
                  <p className="font-medium">Error:</p>
                  <p>{error}</p>
                </div>
              )}

              {/* Create Button */}
              <div className="text-center">
                <button
                  type="submit"
                  disabled={
                    isCreating ||
                    !formData.agentName ||
                    !formData.initialGreeting
                  }
                  className="bg-[#E5A303] hover:bg-[#d49402] disabled:bg-[#a5a5a5] disabled:cursor-not-allowed text-white font-bold py-4 px-12 rounded-full text-xl transition-all duration-300 transform hover:scale-105 shadow-lg disabled:transform-none"
                >
                  {isCreating ? (
                    <div className="flex items-center space-x-2">
                      <div className="w-5 h-5 border-2 border-white border-t-transparent rounded-full animate-spin"></div>
                      <span>Creating Agent...</span>
                    </div>
                  ) : (
                    'Create Agent'
                  )}
                </button>
              </div>
            </form>
          </div>

          {/* Features Info */}
          <div className="mt-12 bg-white rounded-2xl p-8 shadow-lg border border-[#e0ddcc]">
            <h3 className="text-2xl font-semibold text-[#3b3b3b] mb-6 text-center">
              What Happens Next?
            </h3>
            <div className="grid md:grid-cols-3 gap-6">
              <div className="text-center">
                <div className="w-16 h-16 bg-[#E5A303] rounded-full flex items-center justify-center mx-auto mb-4">
                  <span className="text-2xl font-bold text-white">1</span>
                </div>
                <h4 className="font-semibold text-[#3b3b3b] mb-2">
                  Get Phone Number
                </h4>
                <p className="text-[#a5a5a5] text-sm">
                  We'll assign you a dedicated phone number
                </p>
              </div>
              <div className="text-center">
                <div className="w-16 h-16 bg-[#E5A303] rounded-full flex items-center justify-center mx-auto mb-4">
                  <span className="text-2xl font-bold text-white">2</span>
                </div>
                <h4 className="font-semibold text-[#3b3b3b] mb-2">
                  Agent Setup
                </h4>
                <p className="text-[#a5a5a5] text-sm">
                  Your agent will be configured and ready to use
                </p>
              </div>
              <div className="text-center">
                <div className="w-16 h-16 bg-[#E5A303] rounded-full flex items-center justify-center mx-auto mb-4">
                  <span className="text-2xl font-bold text-white">3</span>
                </div>
                <h4 className="font-semibold text-[#3b3b3b] mb-2">
                  Start Receiving Calls
                </h4>
                <p className="text-[#a5a5a5] text-sm">
                  Your agent is ready to handle calls 24/7
                </p>
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* Phone Number Modal */}
      {showPhoneModal && (
        <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
          <div className="bg-white rounded-2xl p-8 max-w-md mx-4 shadow-2xl">
            <div className="text-center">
              <div className="w-16 h-16 bg-green-500 rounded-full flex items-center justify-center mx-auto mb-6">
                <svg
                  className="w-8 h-8 text-white"
                  fill="none"
                  stroke="currentColor"
                  viewBox="0 0 24 24"
                >
                  <path
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    strokeWidth={2}
                    d="M5 13l4 4L19 7"
                  />
                </svg>
              </div>
              <h3 className="text-2xl font-bold text-[#3b3b3b] mb-4">
                Your Agent is Ready!
              </h3>
              <p className="text-[#a5a5a5] mb-6">
                Your new voice agent has been created successfully.
              </p>
              <div className="bg-[#f8f3e0] rounded-lg p-4 mb-6">
                <p className="text-sm text-[#a5a5a5] mb-2">
                  Your New Phone Number:
                </p>
                <div className="flex items-center justify-center space-x-2">
                  <span className="text-2xl font-bold text-[#3b3b3b]">
                    {phoneNumber}
                  </span>
                  <button
                    onClick={handleCopyPhoneNumber}
                    className="p-2 text-[#E5A303] hover:bg-[#E5A303] hover:text-white rounded-lg transition-colors"
                    title="Copy phone number"
                  >
                    <svg
                      className="w-5 h-5"
                      fill="none"
                      stroke="currentColor"
                      viewBox="0 0 24 24"
                    >
                      <path
                        strokeLinecap="round"
                        strokeLinejoin="round"
                        strokeWidth={2}
                        d="M8 16H6a2 2 0 01-2-2V6a2 2 0 012-2h8a2 2 0 012 2v2m-6 12h8a2 2 0 002-2v-8a2 2 0 00-2-2h-8a2 2 0 00-2 2v8a2 2 0 002 2z"
                      />
                    </svg>
                  </button>
                </div>
              </div>
              {isFromSubscription ? (
                // From subscription: show "Go to Voice Agent Dashboard" button
                <button
                  onClick={() => {
                    setShowPhoneModal(false);
                    navigate('/voice-agent-main');
                  }}
                  className="bg-[#E5A303] hover:bg-[#d49402] text-white font-bold py-3 px-8 rounded-full transition-all duration-300"
                >
                  Go to Voice Agent Dashboard
                </button>
              ) : (
                // From dashboard: show "OK" button (returns to dashboard)
                <button
                  onClick={handleOK}
                  className="bg-[#E5A303] hover:bg-[#d49402] text-white font-bold py-3 px-8 rounded-full transition-all duration-300"
                >
                  OK
                </button>
              )}
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

export default CreateAgent;
