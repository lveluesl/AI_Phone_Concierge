import React from 'react';
import { useNavigate } from 'react-router-dom';

const VoiceAgentIndex: React.FC = () => {
  const navigate = useNavigate();

  const benefits = [
    {
      icon: '🤖',
      title: 'Meet Your Voice Agent',
      description: 'AI-powered assistant to handle your business calls 24/7',
    },
    {
      icon: '📱',
      title: 'Create Your Own Agent',
      description: 'Get dedicated phone number and customization',
    },
    {
      icon: '⏰',
      title: 'Save Time and Reduce Stress',
      description: 'Help you manage calls efficiently',
    },
    {
      icon: '🎯',
      title: 'Avoid Missing Leads',
      description: 'Extract key details and provide summary',
    },
    {
      icon: '❓',
      title: 'Handle Repetitive FAQs',
      description: 'Answer FAQs and route after-hours calls',
    },
  ];

  const handleGetAgent = () => {
    // Navigate to PRO subscription page
    navigate('/ai-agent-pro-subscription');
  };

  return (
    <div className="min-h-screen bg-gradient-to-br from-[#f9f7f4] to-[#f5f2ed]">
      <div className="container mx-auto px-4 py-16 bg-transparent">
        <div className="max-w-6xl mx-auto">
          {/* Header */}
          <div className="text-center mb-16">
            <h1 className="text-5xl font-bold text-[#3b3b3b] mb-6">
              Meet Your Voice Agent
            </h1>
            <p className="text-xl text-[#a5a5a5] max-w-2xl mx-auto">
              Transform your business with AI-powered call handling
            </p>
          </div>

          {/* Benefits Grid */}
          <div className="grid md:grid-cols-2 lg:grid-cols-3 gap-8 mb-12">
            {benefits.map((benefit, index) => (
              <div
                key={index}
                className="bg-white rounded-2xl p-6 shadow-lg border border-[#e0ddcc] hover:shadow-xl transition-shadow"
              >
                <div className="text-4xl mb-4">{benefit.icon}</div>
                <h3 className="text-xl font-semibold text-[#3b3b3b] mb-2">
                  {benefit.title}
                </h3>
                <p className="text-[#a5a5a5]">{benefit.description}</p>
              </div>
            ))}
          </div>

          {/* CTA Button */}
          <div className="text-center">
            <button
              onClick={handleGetAgent}
              className="bg-[#E5A303] hover:bg-[#d49402] text-white font-bold py-4 px-12 rounded-full text-xl transition-all duration-300 transform hover:scale-105 shadow-lg"
            >
              Get Your Agent Now
            </button>
          </div>

          {/* Quick Access for Testing */}
          <div className="mt-8 text-center">
            <button
              onClick={() => navigate('/voice-agent-main')}
              className="text-sm text-[#a5a5a5] hover:text-[#E5A303] underline"
            >
              Already have an agent? Go to Dashboard
            </button>
          </div>
        </div>
      </div>
    </div>
  );
};

export default VoiceAgentIndex;
