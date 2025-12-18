import React, { useState, useEffect, useMemo } from 'react';
import { useNavigate } from 'react-router-dom';
import { voiceAgentRpc, CallRecord } from '../api/voiceAgentRpc';
import MakeCallModal from '../components/MakeCallModal';
import { useVoiceAgent } from '../contexts/VoiceAgentContext';

interface CallHistory {
  id: string;
  title: string;
  date: string;
  type: 'inbound' | 'outbound';
  duration: string;
  status: 'completed' | 'missed' | 'in-progress';
  phoneNumber?: string;
  transcript?: string;
  summary?: string;
  createdAt: string; // Store for sorting
  keyPoints?: string[];
  sentiment?: 'positive' | 'neutral' | 'negative';
  tags?: string[];
}

const VoiceAgentMain: React.FC = () => {
  const navigate = useNavigate();
  const {
    agents,
    allCallRecords,
    isLoadingAgents,
    isLoadingCalls,
    refreshCalls,
    refreshAll,
  } = useVoiceAgent();
  const [activeTab, setActiveTab] = useState<'inbound' | 'outbound'>('inbound');
  const [inboundCalls, setInboundCalls] = useState<CallHistory[]>([]);
  const [outboundCalls, setOutboundCalls] = useState<CallHistory[]>([]);
  const isLoading = isLoadingAgents || isLoadingCalls;
  const [isMakeCallModalOpen, setIsMakeCallModalOpen] = useState(false);

  // Ensure access is granted when on dashboard (user is already authenticated)
  useEffect(() => {
    sessionStorage.setItem('siteAccessGranted', 'true');
  }, []);

  // Ensure data is loaded on first visit, but avoid reloading when
  // returning from other pages if we already have data in context.
  useEffect(() => {
    const shouldLoadAgents = agents.length === 0 && !isLoadingAgents;
    const shouldLoadCalls =
      agents.length > 0 &&
      allCallRecords.length === 0 &&
      !isLoadingCalls;

    if (shouldLoadAgents) {
      refreshAll().catch(error => {
        // eslint-disable-next-line no-console
        console.error('Failed to load agents/user on dashboard mount:', error);
      });
      return;
    }

    if (shouldLoadCalls) {
      refreshCalls().catch(error => {
        // eslint-disable-next-line no-console
        console.error('Failed to load calls on dashboard mount:', error);
      });
    }
  }, [
    agents.length,
    allCallRecords.length,
    isLoadingAgents,
    isLoadingCalls,
    refreshAll,
    refreshCalls,
  ]);

  const [showOutboundModal, setShowOutboundModal] = useState(false);
  const [outboundPhoneNumber, setOutboundPhoneNumber] = useState('');
  const [outboundInstructions, setOutboundInstructions] = useState('');
  const [selectedAgentId, setSelectedAgentId] = useState<string>('');
  const [availableAgents, setAvailableAgents] = useState<
    Array<{ id: string; name: string }>
  >([]);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [submitError, setSubmitError] = useState<string | null>(null);
  const [submitSuccess, setSubmitSuccess] = useState(false);

  // convert CallRecord to CallHistory format
  const convertCallRecordToCallHistory = (call: CallRecord): CallHistory => {
    const displayDate = new Date(call.createdAt).toLocaleString();

    const durationSec = call.durationSec || 0;
    const duration = Math.floor(durationSec / 60);
    const seconds = durationSec % 60;
    const durationStr = `${duration}:${seconds.toString().padStart(2, '0')}`;

    return {
      id: call.id,
      title: call.from || call.to || 'Call',
      date: displayDate,
      type: call.direction === 'IN' ? 'inbound' : 'outbound',
      duration: durationStr,
      status: call.status.toLowerCase() as
        | 'completed'
        | 'missed'
        | 'in-progress',
      phoneNumber: call.from || call.to,
      transcript: '', // Transcript needs to be loaded separately
      summary: '', // Summary needs to be loaded separately
      createdAt: call.createdAt, // Store for sorting
      keyPoints: [],
      sentiment: 'neutral' as 'positive' | 'neutral' | 'negative',
      tags: [],
    };
  };


  // Update available agents for outbound call modal when agents change
  useEffect(() => {
    if (agents.length > 0) {
      setAvailableAgents(agents.map(a => ({ id: a.id, name: a.name })));
      // Set first agent as default if available (only once)
      if (selectedAgentId === '') {
        setSelectedAgentId(agents[0].id);

      }
    }
  }, [agents, selectedAgentId]);

  // Process call records from context when they change
  useEffect(() => {
    if (allCallRecords.length > 0) {
      const callHistories = allCallRecords.map(convertCallRecordToCallHistory);

      // Sort by createdAt timestamp (most recent first)
      const sortedCalls = [...callHistories].sort((a, b) => {
        const timeA = new Date(a.createdAt).getTime();
        const timeB = new Date(b.createdAt).getTime();
        return timeB - timeA; // Most recent first
      });

      const inbound = sortedCalls.filter((c) => c.type === 'inbound');
      const outbound = sortedCalls.filter((c) => c.type === 'outbound');

      setInboundCalls(inbound);
      setOutboundCalls(outbound);
    } else {
      setInboundCalls([]);
      setOutboundCalls([]);
    }
  }, [allCallRecords]);

  // Calculate metrics
  const metrics = useMemo(() => {
    const today = new Date();
    today.setHours(0, 0, 0, 0);

    // Filter calls from today
    const callsToday = allCallRecords.filter((call) => {
      const callDate = new Date(call.createdAt);
      callDate.setHours(0, 0, 0, 0);
      return callDate.getTime() === today.getTime();
    });

    // Count inbound and outbound calls
    const inboundCount = allCallRecords.filter(
      (call) => call.direction === 'IN'
    ).length;
    const outboundCount = allCallRecords.filter(
      (call) => call.direction === 'OUT'
    ).length;

    // Calculate average duration
    const callsWithDuration = allCallRecords.filter(
      (call) => call.durationSec !== undefined && call.durationSec !== null
    );
    const totalDuration =
      callsWithDuration.reduce(
        (sum, call) => sum + (call.durationSec || 0),
        0
      ) / (callsWithDuration.length || 1);
    const avgMinutes = Math.floor(totalDuration / 60);
    const avgSeconds = Math.floor(totalDuration % 60);
    const avgDurationStr = `${avgMinutes}:${avgSeconds
      .toString()
      .padStart(2, '0')}`;

    return {
      totalCallsToday: callsToday.length,
      inboundCalls: inboundCount,
      outboundCalls: outboundCount,
      avgDuration: avgDurationStr,
    };
  }, [allCallRecords]);

  const handleCallClick = (call: CallHistory) => {
    navigate(`/call-history/${call.id}`, {
      state: {
        call,
        from: '/voice-agent-main',
      },
    });
  };

  const handleInitiateOutboundCall = () => {
    // Check if we have agents
    if (availableAgents.length === 0) {
      alert('Please create an agent first before making outbound calls.');
      return;
    }
    setShowOutboundModal(true);
    setSubmitError(null);
    setSubmitSuccess(false);
  };

  const handleCloseOutboundModal = () => {
    setShowOutboundModal(false);
    setOutboundPhoneNumber('');
    setOutboundInstructions('');
    setSubmitError(null);
    setSubmitSuccess(false);
  };

  const handleSubmitOutboundCall = async () => {
    if (!selectedAgentId) {
      setSubmitError('Please select an agent');
      return;
    }
    if (!outboundPhoneNumber.trim()) {
      setSubmitError('Please enter a phone number');
      return;
    }
    if (!outboundInstructions.trim()) {
      setSubmitError('Please enter instructions for the call');
      return;
    }

    // Basic phone number validation (E.164 format)
    const phoneRegex = /^\+[1-9]\d{1,14}$/;
    if (!phoneRegex.test(outboundPhoneNumber.trim())) {
      setSubmitError(
        'Please enter phone number in E.164 format (e.g., +1234567890)'
      );
      return;
    }

    setIsSubmitting(true);
    setSubmitError(null);
    setSubmitSuccess(false);

    try {
      const result = await voiceAgentRpc.startOutboundCall({
        agentId: selectedAgentId,
        to: outboundPhoneNumber.trim(),
        instructions: outboundInstructions.trim(),
      });

      if (result.callId) {
        setSubmitSuccess(true);
        // Refresh call history from context after a short delay to allow backend to save
        setTimeout(() => {
          refreshCalls();
        }, 1500);
      } else {
        setSubmitError('Failed to start outbound call');
      }
    } catch (error: any) {
      console.error('Failed to start outbound call:', error);
      setSubmitError(
        error.response?.data?.error ||
          error.message ||
          'Failed to start outbound call'
      );
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleViewProfile = () => {
    navigate('/user-profile');
  };

  const handleLogout = () => {
    // Clear authentication tokens
    localStorage.removeItem('authToken');
    localStorage.removeItem('refreshToken');
    // Clear session access
    sessionStorage.removeItem('siteAccessGranted');
    // Navigate to login page
    navigate('/access', { replace: true });
  };

  const handleCreateAgent = () => {
    navigate('/create-agent', {
      state: { from: '/voice-agent-main' },
    });
  };

  const handleCloseModal = () => {
    setIsMakeCallModalOpen(false);
  };

  const handleModalSuccess = () => {
    // Refresh the call data after modal action
    setIsMakeCallModalOpen(false);
    // Refresh calls from context
    refreshCalls();
  };

  const getStatusColor = (status: string) => {
    switch (status) {
      case 'completed':
        return 'text-green-600 bg-green-100';
      case 'missed':
        return 'text-red-600 bg-red-100';
      case 'in-progress':
        return 'text-blue-600 bg-blue-100';
      default:
        return 'text-gray-600 bg-gray-100';
    }
  };

  const getStatusIcon = (status: string) => {
    switch (status) {
      case 'completed':
        return (
          <svg
            className="w-4 h-4"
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
        );
      case 'missed':
        return (
          <svg
            className="w-4 h-4"
            fill="none"
            stroke="currentColor"
            viewBox="0 0 24 24"
          >
            <path
              strokeLinecap="round"
              strokeLinejoin="round"
              strokeWidth={2}
              d="M6 18L18 6M6 6l12 12"
            />
          </svg>
        );
      case 'in-progress':
        return (
          <svg
            className="w-4 h-4"
            fill="none"
            stroke="currentColor"
            viewBox="0 0 24 24"
          >
            <path
              strokeLinecap="round"
              strokeLinejoin="round"
              strokeWidth={2}
              d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"
            />
          </svg>
        );
      default:
        return null;
    }
  };

  const currentCalls = activeTab === 'inbound' ? inboundCalls : outboundCalls;

  if (isLoading) {
    return (
      <div className="min-h-screen bg-gradient-to-br from-[#f9f7f4] to-[#f5f2ed] flex items-center justify-center">
        <div className="text-center">
          <div className="w-8 h-8 border-4 border-[#E5A303] border-t-transparent rounded-full animate-spin mx-auto mb-4"></div>
          <p className="text-[#3b3b3b]">Loading call history...</p>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gradient-to-br from-[#f9f7f4] to-[#f5f2ed]">
      {/* Header */}
      <div className="bg-white shadow-sm border-b border-[#e0ddcc]">
        <div className="container mx-auto px-4 py-4">
          <div className="flex items-center justify-between">
            <div className="flex items-center space-x-4">
              <h1 className="text-2xl font-bold text-[#3b3b3b]">
                Voice Agent Dashboard
              </h1>
            </div>
            <div className="flex items-center space-x-2">
              <button
                onClick={handleCreateAgent}
                className="bg-[#E5A303] hover:bg-[#d49402] text-white font-semibold py-2 px-4 rounded-lg transition-colors flex items-center space-x-2"
              >
                <svg
                  className="w-4 h-4"
                  fill="none"
                  stroke="currentColor"
                  viewBox="0 0 24 24"
                >
                  <path
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    strokeWidth={2}
                    d="M12 6v6m0 0v6m0-6h6m-6 0H6"
                  />
                </svg>
                <span>Create Agent</span>
              </button>
              <button
                onClick={handleLogout}
                className="flex items-center space-x-2 px-4 py-2 text-[#a5a5a5] hover:text-[#3b3b3b] hover:bg-[#f8f3e0] rounded-lg transition-colors"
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
                    d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1"
                  />
                </svg>
                <span className="font-medium">Logout</span>
              </button>
              <button
                onClick={handleViewProfile}
                className="p-2 text-[#a5a5a5] hover:text-[#3b3b3b] hover:bg-[#f8f3e0] rounded-lg transition-colors"
                title="User Profile"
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
                    d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z"
                  />
                </svg>
              </button>
            </div>
          </div>
        </div>
      </div>

      <div className="container mx-auto px-4 py-8 bg-transparent">
        <div className="max-w-6xl mx-auto">
          {/* Stats Cards */}
          <div className="grid md:grid-cols-4 gap-6 mb-8">
            <div className="bg-white rounded-lg p-6 shadow-sm border border-[#e0ddcc]">
              <div className="flex items-center justify-between">
                <div>
                  <p className="text-sm text-[#a5a5a5]">Total Calls Today</p>
                  <p className="text-2xl font-bold text-[#3b3b3b]">
                    {metrics.totalCallsToday}
                  </p>
                </div>
                <div className="w-12 h-12 bg-[#E5A303] bg-opacity-20 rounded-lg flex items-center justify-center">
                  <svg
                    className="w-6 h-6 text-[#E5A303]"
                    fill="none"
                    stroke="currentColor"
                    viewBox="0 0 24 24"
                  >
                    <path
                      strokeLinecap="round"
                      strokeLinejoin="round"
                      strokeWidth={2}
                      d="M3 5a2 2 0 012-2h3.28a1 1 0 01.948.684l1.498 4.493a1 1 0 01-.502 1.21l-2.257 1.13a11.042 11.042 0 005.516 5.516l1.13-2.257a1 1 0 011.21-.502l4.493 1.498a1 1 0 01.684.949V19a2 2 0 01-2 2h-1C9.716 21 3 14.284 3 6V5z"
                    />
                  </svg>
                </div>
              </div>
            </div>
            <div className="bg-white rounded-lg p-6 shadow-sm border border-[#e0ddcc]">
              <div className="flex items-center justify-between">
                <div>
                  <p className="text-sm text-[#a5a5a5]">Inbound Calls</p>
                  <p className="text-2xl font-bold text-[#3b3b3b]">
                    {metrics.inboundCalls}
                  </p>
                </div>
                <div className="w-12 h-12 bg-green-500 bg-opacity-20 rounded-lg flex items-center justify-center">
                  <svg
                    className="w-6 h-6 text-green-500"
                    fill="none"
                    stroke="currentColor"
                    viewBox="0 0 24 24"
                  >
                    <path
                      strokeLinecap="round"
                      strokeLinejoin="round"
                      strokeWidth={2}
                      d="M17 8h2a2 2 0 012 2v6a2 2 0 01-2 2h-2v4l-4-4H9a1.994 1.994 0 01-1.414-.586m0 0L11 14h4a2 2 0 002-2V6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2v4l.586-.586z"
                    />
                  </svg>
                </div>
              </div>
            </div>
            <div className="bg-white rounded-lg p-6 shadow-sm border border-[#e0ddcc]">
              <div className="flex items-center justify-between">
                <div>
                  <p className="text-sm text-[#a5a5a5]">Outbound Calls</p>
                  <p className="text-2xl font-bold text-[#3b3b3b]">
                    {metrics.outboundCalls}
                  </p>
                </div>
                <div className="w-12 h-12 bg-blue-500 bg-opacity-20 rounded-lg flex items-center justify-center">
                  <svg
                    className="w-6 h-6 text-blue-500"
                    fill="none"
                    stroke="currentColor"
                    viewBox="0 0 24 24"
                  >
                    <path
                      strokeLinecap="round"
                      strokeLinejoin="round"
                      strokeWidth={2}
                      d="M12 19l9 2-9-18-9 18 9-2zm0 0v-8"
                    />
                  </svg>
                </div>
              </div>
            </div>
            <div className="bg-white rounded-lg p-6 shadow-sm border border-[#e0ddcc]">
              <div className="flex items-center justify-between">
                <div>
                  <p className="text-sm text-[#a5a5a5]">Avg. Duration</p>
                  <p className="text-2xl font-bold text-[#3b3b3b]">
                    {metrics.avgDuration}
                  </p>
                </div>
                <div className="w-12 h-12 bg-purple-500 bg-opacity-20 rounded-lg flex items-center justify-center">
                  <svg
                    className="w-6 h-6 text-purple-500"
                    fill="none"
                    stroke="currentColor"
                    viewBox="0 0 24 24"
                  >
                    <path
                      strokeLinecap="round"
                      strokeLinejoin="round"
                      strokeWidth={2}
                      d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"
                    />
                  </svg>
                </div>
              </div>
            </div>
          </div>

          {/* Navigation Tabs */}
          <div className="bg-white rounded-lg shadow-sm border border-[#e0ddcc] mb-6">
            <div className="flex border-b border-[#e0ddcc]">
              <button
                onClick={() => setActiveTab('inbound')}
                className={`flex-1 py-4 px-6 text-center font-medium transition-colors ${
                  activeTab === 'inbound'
                    ? 'text-[#E5A303] border-b-2 border-[#E5A303]'
                    : 'text-[#a5a5a5] hover:text-[#3b3b3b]'
                }`}
              >
                Inbound Call History
              </button>
              <button
                onClick={() => setActiveTab('outbound')}
                className={`flex-1 py-4 px-6 text-center font-medium transition-colors ${
                  activeTab === 'outbound'
                    ? 'text-[#E5A303] border-b-2 border-[#E5A303]'
                    : 'text-[#a5a5a5] hover:text-[#3b3b3b]'
                }`}
              >
                Outbound Call History
              </button>
            </div>

            {/* Outbound Call Button */}
            {activeTab === 'outbound' && (
              <div className="p-6 border-b border-[#e0ddcc]">
                <button
                  onClick={handleInitiateOutboundCall}
                  className="bg-[#E5A303] hover:bg-[#d49402] text-white font-semibold py-3 px-6 rounded-lg transition-colors flex items-center space-x-2"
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
                      d="M12 19l9 2-9-18-9 18 9-2zm0 0v-8"
                    />
                  </svg>
                  <span>Initiate an Outbound Call</span>
                </button>
              </div>
            )}

            {/* Outbound Call Modal */}
            {showOutboundModal && (
              <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
                <div className="bg-white rounded-lg shadow-xl max-w-md w-full mx-4">
                  <div className="p-6">
                    <div className="flex items-center justify-between mb-4">
                      <h2 className="text-2xl font-bold text-[#3b3b3b]">
                        Initiate Outbound Call
                      </h2>
                      <button
                        onClick={handleCloseOutboundModal}
                        className="text-[#a5a5a5] hover:text-[#3b3b3b]"
                      >
                        <svg
                          className="w-6 h-6"
                          fill="none"
                          stroke="currentColor"
                          viewBox="0 0 24 24"
                        >
                          <path
                            strokeLinecap="round"
                            strokeLinejoin="round"
                            strokeWidth={2}
                            d="M6 18L18 6M6 6l12 12"
                          />
                        </svg>
                      </button>
                    </div>

                    {submitSuccess ? (
                      <div className="text-center py-8">
                        <div className="w-16 h-16 bg-green-100 rounded-full flex items-center justify-center mx-auto mb-4">
                          <svg
                            className="w-8 h-8 text-green-600"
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
                        <p className="text-lg font-semibold text-[#3b3b3b] mb-2">
                          Call Queued Successfully!
                        </p>
                        <p className="text-sm text-[#a5a5a5]">
                          The call will be placed shortly. Refreshing...
                        </p>
                      </div>
                    ) : (
                      <>
                        {/* Agent Selection */}
                        <div className="mb-4">
                          <label className="block text-sm font-medium text-[#3b3b3b] mb-2">
                            Select Agent
                          </label>
                          <select
                            value={selectedAgentId}
                            onChange={(e) => setSelectedAgentId(e.target.value)}
                            className="w-full px-4 py-2 border border-[#e0ddcc] rounded-lg focus:outline-none focus:ring-2 focus:ring-[#E5A303] focus:border-transparent"
                            disabled={isSubmitting}
                          >
                            {availableAgents.map((agent) => (
                              <option key={agent.id} value={agent.id}>
                                {agent.name}
                              </option>
                            ))}
                          </select>
                        </div>

                        {/* Phone Number Input */}
                        <div className="mb-4">
                          <label className="block text-sm font-medium text-[#3b3b3b] mb-2">
                            Phone Number <span className="text-red-500">*</span>
                          </label>
                          <input
                            type="tel"
                            value={outboundPhoneNumber}
                            onChange={(e) =>
                              setOutboundPhoneNumber(e.target.value)
                            }
                            placeholder="+1234567890"
                            className="w-full px-4 py-2 border border-[#e0ddcc] rounded-lg focus:outline-none focus:ring-2 focus:ring-[#E5A303] focus:border-transparent"
                            disabled={isSubmitting}
                          />
                          <p className="text-xs text-[#a5a5a5] mt-1">
                            Enter in E.164 format (e.g., +1234567890)
                          </p>
                        </div>

                        {/* Instructions Input */}
                        <div className="mb-4">
                          <label className="block text-sm font-medium text-[#3b3b3b] mb-2">
                            Instructions <span className="text-red-500">*</span>
                          </label>
                          <textarea
                            value={outboundInstructions}
                            onChange={(e) =>
                              setOutboundInstructions(e.target.value)
                            }
                            placeholder="Enter instructions for the AI agent (e.g., 'Call to schedule a meeting for next week')"
                            rows={4}
                            className="w-full px-4 py-2 border border-[#e0ddcc] rounded-lg focus:outline-none focus:ring-2 focus:ring-[#E5A303] focus:border-transparent resize-none"
                            disabled={isSubmitting}
                          />
                        </div>

                        {/* Error Message */}
                        {submitError && (
                          <div className="mb-4 p-3 bg-red-50 border border-red-200 rounded-lg">
                            <p className="text-sm text-red-600">
                              {submitError}
                            </p>
                          </div>
                        )}

                        {/* Action Buttons */}
                        <div className="flex space-x-3">
                          <button
                            onClick={handleCloseOutboundModal}
                            className="flex-1 px-4 py-2 border border-[#e0ddcc] text-[#3b3b3b] rounded-lg hover:bg-[#f8f3e0] transition-colors"
                            disabled={isSubmitting}
                          >
                            Cancel
                          </button>
                          <button
                            onClick={handleSubmitOutboundCall}
                            disabled={isSubmitting}
                            className="flex-1 px-4 py-2 bg-[#E5A303] hover:bg-[#d49402] text-white font-semibold rounded-lg transition-colors disabled:opacity-50 disabled:cursor-not-allowed flex items-center justify-center space-x-2"
                          >
                            {isSubmitting ? (
                              <>
                                <div className="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin"></div>
                                <span>Starting Call...</span>
                              </>
                            ) : (
                              <>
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
                                    d="M3 5a2 2 0 012-2h3.28a1 1 0 01.948.684l1.498 4.493a1 1 0 01-.502 1.21l-2.257 1.13a11.042 11.042 0 005.516 5.516l1.13-2.257a1 1 0 011.21-.502l4.493 1.498a1 1 0 01.684.949V19a2 2 0 01-2 2h-1C9.716 21 3 14.284 3 6V5z"
                                  />
                                </svg>
                                <span>Start Call</span>
                              </>
                            )}
                          </button>
                        </div>
                      </>
                    )}
                  </div>
                </div>
              </div>
            )}

            {/* Call History List */}
            <div className="divide-y divide-[#e0ddcc]">
              {currentCalls.length === 0 ? (
                <div className="p-8 text-center text-[#a5a5a5]">
                  <svg
                    className="w-12 h-12 mx-auto mb-4 text-[#a5a5a5]"
                    fill="none"
                    stroke="currentColor"
                    viewBox="0 0 24 24"
                  >
                    <path
                      strokeLinecap="round"
                      strokeLinejoin="round"
                      strokeWidth={2}
                      d="M3 5a2 2 0 012-2h3.28a1 1 0 01.948.684l1.498 4.493a1 1 0 01-.502 1.21l-2.257 1.13a11.042 11.042 0 005.516 5.516l1.13-2.257a1 1 0 011.21-.502l4.493 1.498a1 1 0 01.684.949V19a2 2 0 01-2 2h-1C9.716 21 3 14.284 3 6V5z"
                    />
                  </svg>
                  <p>No {activeTab} calls yet</p>
                </div>
              ) : (
                currentCalls.map((call) => (
                  <div
                    key={call.id}
                    onClick={() => handleCallClick(call)}
                    className="p-6 hover:bg-[#f8f3e0] cursor-pointer transition-colors"
                  >
                    <div className="flex items-center justify-between">
                      <div className="flex-1">
                        <h3 className="text-lg font-semibold text-[#3b3b3b] mb-1">
                          {call.title}
                        </h3>
                        <div className="flex items-center space-x-4 text-sm text-[#a5a5a5]">
                          <span>{call.date}</span>
                          <span>Duration: {call.duration}</span>
                        </div>
                      </div>
                      <div className="flex items-center space-x-3">
                        <span
                          className={`px-3 py-1 rounded-full text-xs font-medium flex items-center space-x-1 ${getStatusColor(
                            call.status
                          )}`}
                        >
                          {getStatusIcon(call.status)}
                          <span className="capitalize">
                            {call.status.replace('-', ' ')}
                          </span>
                        </span>
                        <svg
                          className="w-5 h-5 text-[#a5a5a5]"
                          fill="none"
                          stroke="currentColor"
                          viewBox="0 0 24 24"
                        >
                          <path
                            strokeLinecap="round"
                            strokeLinejoin="round"
                            strokeWidth={2}
                            d="M9 5l7 7-7 7"
                          />
                        </svg>
                      </div>
                    </div>
                  </div>
                ))
              )}
            </div>
          </div>
        </div>
      </div>

      {/* Make Call Modal */}
      <MakeCallModal
        isOpen={isMakeCallModalOpen}
        onClose={handleCloseModal}
        onSuccess={handleModalSuccess}
      />
    </div>
  );
};

export default VoiceAgentMain;
