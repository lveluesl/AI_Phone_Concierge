import React, { useEffect, useState } from 'react';
import { useNavigate, useLocation } from 'react-router-dom';
import {
  voiceAgentRpc,
  User,
  Agent,
  CallRecord,
  MonthSummary,
} from '../api/voiceAgentRpc';
import BillingCallHistory from './BillingCallHistory';
import { useVoiceAgent } from '../contexts/VoiceAgentContext';

// Popular ElevenLabs voices with their IDs
const ELEVENLABS_VOICES = [
  { id: '21m00Tcm4TlvDq8ikWAM', name: 'Rachel - Professional Female' },
  { id: 'AZnzlk1XvdvUeBnXmlld', name: 'Domi - Professional Female' },
  { id: 'EXAVITQu4vr4xnSDxMaL', name: 'Bella - Professional Female' },
  { id: 'ErXwobaYiN019PkySvjV', name: 'Antoni - Professional Male' },
  { id: 'MF3mGyEYCl7XYWbV9V6O', name: 'Elli - Friendly Female' },
  { id: 'TxGEqnHWrfWFTfGW9XjX', name: 'Josh - Friendly Male' },
  { id: 'VR6AewLTigWG4xSOukaG', name: 'Arnold - Deep Male' },
  { id: 'pNInz6obpgDQGcFmaJgB', name: 'Adam - Professional Male' },
  { id: 'yoZ06aMxZJJ28mfd3POQ', name: 'Sam - Friendly Male' },
  { id: 'JBFqnCBsd6RMkjVDRZzb', name: 'Grace - Professional Female' },
];

const UserProfile: React.FC = () => {
  const navigate = useNavigate();
  const location = useLocation();
  const { agents, allCallRecords, userData, isLoadingAgents, isLoadingCalls, isLoadingUser, refreshUser, refreshAll } = useVoiceAgent();
  const [recentCalls, setRecentCalls] = useState<CallRecord[]>([]);
  const [allCalls, setAllCalls] = useState<CallRecord[]>([]);
  const isLoading = isLoadingAgents || isLoadingCalls || isLoadingUser;
  const [activeTab, setActiveTab] = useState<'recent-calls' | 'agents' | 'billing'>(
    'agents'
  );
  const [refreshKey, setRefreshKey] = useState(0);
  const [showBillingHistory, setShowBillingHistory] = useState(false);
  const [currentMonthSummary, setCurrentMonthSummary] = useState<MonthSummary | null>(null);
  const [isLoadingBilling, setIsLoadingBilling] = useState(false);
  const [totalCost, setTotalCost] = useState<number>(0); // Total cost across all months
  const [isLoadingTotalCost, setIsLoadingTotalCost] = useState(false);
  const [isLoadingSubscription, setIsLoadingSubscription] = useState(false);
  const [editingAgent, setEditingAgent] = useState<Agent | null>(null);
  const [editGreeting, setEditGreeting] = useState('');
  const [isSaving, setIsSaving] = useState(false);
  const [deletingAgent, setDeletingAgent] = useState<Agent | null>(null);
  const [isDeleting, setIsDeleting] = useState(false);

  // Update calls from context when they change
  useEffect(() => {
    if (allCallRecords.length > 0) {
      // Store all calls for statistics
      setAllCalls(allCallRecords);
      // Store first 5 for display in recent activity
      setRecentCalls(allCallRecords.slice(0, 5));
    } else {
      setRecentCalls([]);
      setAllCalls([]);
    }
  }, [allCallRecords]);

  // Refresh data when refreshKey changes (e.g., after agent creation/update)
  useEffect(() => {
    if (refreshKey > 0) {
      refreshAll();
    }
  }, [refreshKey, refreshAll]);

  // Refresh user data when returning from subscription pages
  useEffect(() => {
    // Check if we're returning from a subscription page (via URL params or state)
    const urlParams = new URLSearchParams(location.search);
    const subscriptionSuccess = urlParams.get('subscription') === 'success';
    
    if (subscriptionSuccess || location.state?.subscriptionSuccess) {
      // Refresh user data to get updated subscription status
      refreshUser();
      // Clear the URL parameter
      if (subscriptionSuccess) {
        navigate(location.pathname, { replace: true });
      }
    }
  }, [location.search, location.state, navigate, location.pathname, refreshUser]);

  // Load current month billing data when billing tab is active
  useEffect(() => {
    if (activeTab === 'billing') {
      loadCurrentMonthBilling();
    }
  }, [activeTab, refreshKey]);


  const loadTotalCost = async () => {
    try {
      setIsLoadingTotalCost(true);
      // Fetch all billing data (no month filter) to get total cost
      const response = await voiceAgentRpc.listBillingCallDetails(1, 1, undefined);
      setTotalCost(response.totalCost || 0);
    } catch (error) {
      console.error('Failed to load total cost:', error);
      setTotalCost(0);
    } finally {
      setIsLoadingTotalCost(false);
    }
  };

  const handleUpgradeToPro = async () => {
    try {
      setIsLoadingSubscription(true);
      
      // If user doesn't have PRO, redirect to PRO subscription page
      if (userData?.subscriptionStatus !== 'PRO') {
        navigate('/ai-agent-pro-subscription', {
          state: { from: '/user-profile' }
        });
        return;
      }

      // User has PRO, create Voice Agent subscription
      const response = await voiceAgentRpc.createVoiceAgentSubscription();
      // Redirect to Stripe checkout
      if (response.checkoutUrl) {
        window.location.href = response.checkoutUrl;
      } else {
        alert('Failed to create checkout session');
      }
    } catch (error: any) {
      console.error('Failed to create subscription:', error);
      const errorMessage =
        error?.error?.message ||
        error?.response?.data?.error?.message ||
        error?.message ||
        'Failed to create subscription. Please try again.';
      
      // Show user-friendly error messages
      // Commented out PRO subscription check - allow all users to subscribe
      // if (errorMessage.includes('PRO subscription required')) {
      //   // Redirect to PRO subscription page
      //   navigate('/ai-agent-pro-subscription', {
      //     state: { from: '/user-profile' }
      //   });
      // } else if (errorMessage.includes('already active')) {
      if (errorMessage.includes('already active')) {
        alert('You already have an active Voice Agent subscription.');
      } else if (errorMessage.includes('Unauthenticated') || errorMessage.includes('auth token')) {
        alert('Please log in again to continue.');
      } else {
        alert(errorMessage);
      }
    } finally {
      setIsLoadingSubscription(false);
    }
  };

  const loadCurrentMonthBilling = async () => {
    try {
      setIsLoadingBilling(true);
      // Get current month in YYYY-MM format
      const now = new Date();
      const currentMonth = `${now.getFullYear()}-${(now.getMonth() + 1).toString().padStart(2, '0')}`;
      
      console.log('[UserProfile] Loading current month billing:', currentMonth);
      
      // First, load all months to see what's available (without month filter)
      const allMonthsResponse = await voiceAgentRpc.listBillingCallDetails(1, 1, '');
      console.log('[UserProfile] All months available:', allMonthsResponse.allMonths);
      
      // Then, load billing details for current month (limit=1 just to get monthSummary, we don't need the items)
      const response = await voiceAgentRpc.listBillingCallDetails(1, 1, currentMonth);
      
      console.log('[UserProfile] Billing response for', currentMonth, ':', {
        monthSummary: response.monthSummary,
        allMonths: response.allMonths,
        currentMonth,
      });
      
      if (response.monthSummary) {
        // Found data for current month
        console.log('[UserProfile] Found data for current month:', response.monthSummary);
        setCurrentMonthSummary(response.monthSummary);
      } else if (allMonthsResponse.allMonths && allMonthsResponse.allMonths.length > 0) {
        // Check if current month exists in allMonths
        const currentMonthData = allMonthsResponse.allMonths.find(m => m.month === currentMonth);
        if (currentMonthData) {
          console.log('[UserProfile] Found current month in allMonths:', currentMonthData);
          setCurrentMonthSummary(currentMonthData);
        } else {
          // If no data for current month, use the most recent month
          console.log('[UserProfile] No data for current month, using most recent:', allMonthsResponse.allMonths[0]);
          setCurrentMonthSummary(allMonthsResponse.allMonths[0]);
        }
      } else {
        // No billing data at all
        console.log('[UserProfile] No billing data available');
        setCurrentMonthSummary(null);
      }
    } catch (error) {
      console.error('Failed to load current month billing:', error);
      setCurrentMonthSummary(null);
    } finally {
      setIsLoadingBilling(false);
    }
  };

  const refreshData = () => {
    refreshAll();
    setRefreshKey((prev) => prev + 1);
  };

  const handleBackToDashboard = () => {
    navigate('/voice-agent-main');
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

  const handleViewAgent = (agentId: string) => {
    navigate(`/agent-details/${agentId}`);
  };

  const handleViewCall = (callId: string) => {
    navigate(`/call-history/${callId}`, {
      state: { from: '/user-profile' }
    });
  };

  const handleEditGreeting = (agent: Agent) => {
    setEditingAgent(agent);
    setEditGreeting(agent.greeting);
  };

  const handleCloseEditModal = () => {
    setEditingAgent(null);
    setEditGreeting('');
  };

  const handleSaveGreeting = async () => {
    if (!editingAgent || !editGreeting.trim()) {
      return;
    }

    setIsSaving(true);
    try {
      await voiceAgentRpc.updateAgent({
        agentId: editingAgent.id,
        greeting: editGreeting.trim(),
      });

      // Refresh agents from context
      refreshAll();

      handleCloseEditModal();
    } catch (error) {
      console.error('Failed to update greeting:', error);
      alert('Failed to update greeting. Please try again.');
    } finally {
      setIsSaving(false);
    }
  };

  const handleDeleteAgent = (agent: Agent) => {
    setDeletingAgent(agent);
  };

  const handleCloseDeleteModal = () => {
    setDeletingAgent(null);
  };

  const handleConfirmDelete = async () => {
    if (!deletingAgent) {
      return;
    }

    setIsDeleting(true);
    try {
      await voiceAgentRpc.deleteAgent(deletingAgent.id);

      // Refresh data to get updated agent statuses
      refreshData();

      handleCloseDeleteModal();
    } catch (error) {
      console.error('Failed to delete agent:', error);
      alert('Failed to delete agent. Please try again.');
    } finally {
      setIsDeleting(false);
    }
  };

  const handleUpdateAgentSettings = async (
    agentId: string,
    updates: {
      voiceId?: string;
      maxSingleCallDuration?: number;
    }
  ) => {
    try {
      const updateData: any = {
        agentId,
      };

      if (updates.voiceId !== undefined) {
        updateData.elevenLabs = { voiceId: updates.voiceId };
      }
      if (updates.maxSingleCallDuration !== undefined) {
        updateData.settings = {
          maxSingleCallDuration: updates.maxSingleCallDuration,
        };
      }

      await voiceAgentRpc.updateAgent(updateData);

      // Refresh agents from context
      refreshAll();
    } catch (error) {
      console.error('Failed to update agent settings:', error);
      alert('Failed to update settings. Please try again.');
    }
  };

  if (isLoading) {
    return (
      <div className="min-h-screen bg-gradient-to-br from-[#f9f7f4] to-[#f5f2ed] flex items-center justify-center">
        <div className="text-center">
          <div className="w-8 h-8 border-4 border-[#E5A303] border-t-transparent rounded-full animate-spin mx-auto mb-4"></div>
          <p className="text-[#3b3b3b]">Loading profile...</p>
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
              <button
                onClick={handleBackToDashboard}
                className="p-2 text-[#a5a5a5] hover:text-[#3b3b3b] hover:bg-[#f8f3e0] rounded-lg transition-colors"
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
                    d="M15 19l-7-7 7-7"
                  />
                </svg>
              </button>
              <h1 className="text-2xl font-bold text-[#3b3b3b]">
                User Profile
              </h1>
            </div>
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
          </div>
        </div>
      </div>

      <div className="container mx-auto px-4 py-8 bg-transparent">
        <div className="max-w-6xl mx-auto">
          {/* User Info Card */}
          <div className="bg-white rounded-lg shadow-sm border border-[#e0ddcc] p-6 mb-6">
            <div className="flex items-start space-x-6">
              <div className="w-20 h-20 bg-[#E5A303] rounded-full flex items-center justify-center">
                <span className="text-2xl font-bold text-white">
                  {userData?.fullName?.charAt(0) ||
                    userData?.username?.charAt(0) ||
                    'U'}
                </span>
              </div>
              <div className="flex-1">
                <h2 className="text-2xl font-bold text-[#3b3b3b] mb-2">
                  {userData?.fullName || userData?.username || 'User'}
                </h2>
                <p className="text-[#a5a5a5] mb-4">{userData?.email}</p>
                <div className="flex items-center space-x-4 flex-wrap gap-2">
                  {/* PRO Subscription Badge - always show since users on this page have PRO */}
                  <span className="px-3 py-1 rounded-full text-sm font-medium bg-green-100 text-green-600">
                    Pro
                  </span>
                  {/* Voice Agent Subscription Badge - always show since users on this page have Voice Agent subscription */}
                  <span className="px-3 py-1 rounded-full text-sm font-medium bg-blue-100 text-blue-600">
                    Voice Agent Pro
                  </span>
                </div>
              </div>
            </div>
          </div>

          {/* Tabs */}
          <div className="bg-white rounded-lg shadow-sm border border-[#e0ddcc] mb-6">
            <div className="flex border-b border-[#e0ddcc]">
              <button
                onClick={() => setActiveTab('agents')}
                className={`px-6 py-4 font-medium transition-colors ${
                  activeTab === 'agents'
                    ? 'text-[#E5A303] border-b-2 border-[#E5A303]'
                    : 'text-[#a5a5a5] hover:text-[#3b3b3b]'
                }`}
              >
                Voice Agents ({agents.length})
              </button>
              <button
                onClick={() => setActiveTab('recent-calls')}
                className={`px-6 py-4 font-medium transition-colors ${
                  activeTab === 'recent-calls'
                    ? 'text-[#E5A303] border-b-2 border-[#E5A303]'
                    : 'text-[#a5a5a5] hover:text-[#3b3b3b]'
                }`}
              >
                Recent Calls
              </button>
              <button
                onClick={() => setActiveTab('billing')}
                className={`px-6 py-4 font-medium transition-colors ${
                  activeTab === 'billing'
                    ? 'text-[#E5A303] border-b-2 border-[#E5A303]'
                    : 'text-[#a5a5a5] hover:text-[#3b3b3b]'
                }`}
              >
                Billing
              </button>
            </div>

            <div className="p-6">
              {activeTab === 'recent-calls' && (
                <div className="space-y-3">
                  {recentCalls.slice(0, 5).map((call) => (
                    <div
                      key={call.id}
                      onClick={() => handleViewCall(call.id)}
                      className="flex items-center justify-between p-4 bg-[#f8f3e0] rounded-lg cursor-pointer hover:bg-[#e0ddcc] transition-colors"
                    >
                      <div>
                        <p className="font-medium text-[#3b3b3b]">
                          {call.from || 'Unknown caller'}
                        </p>
                        <p className="text-sm text-[#a5a5a5]">
                          {new Date(call.createdAt).toLocaleString()}
                        </p>
                      </div>
                      <div className="text-right">
                        <p className="text-sm text-[#3b3b3b]">
                          {Math.floor((call.durationSec || 0) / 60)}:
                          {((call.durationSec || 0) % 60)
                            .toString()
                            .padStart(2, '0')}
                        </p>
                      </div>
                    </div>
                  ))}
                </div>
              )}

              {activeTab === 'agents' && (
                <div className="space-y-4">
                  <div className="flex justify-between items-center">
                    <h3 className="text-lg font-semibold text-[#3b3b3b]">
                      Voice Agents ({agents.length})
                    </h3>
                    <button
                      onClick={refreshData}
                      className="text-[#E5A303] hover:text-[#d49402] font-medium py-2 px-4 rounded-lg border border-[#E5A303] hover:bg-[#E5A303] hover:text-white transition-all duration-300 flex items-center space-x-2"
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
                          d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"
                        />
                      </svg>
                      <span>Refresh</span>
                    </button>
                  </div>
                  {agents.length === 0 ? (
                    <div className="text-center py-12">
                      <svg
                        className="w-16 h-16 text-[#a5a5a5] mx-auto mb-4"
                        fill="none"
                        stroke="currentColor"
                        viewBox="0 0 24 24"
                      >
                        <path
                          strokeLinecap="round"
                          strokeLinejoin="round"
                          strokeWidth={2}
                          d="M19 11a7 7 0 01-7 7m0 0a7 7 0 01-7-7m7 7v4m0 0H8m4 0h4m-4-8a3 3 0 01-3-3V5a3 3 0 116 0v6a3 3 0 01-3 3z"
                        />
                      </svg>
                      <h3 className="text-lg font-semibold text-[#3b3b3b] mb-2">
                        No Voice Agents Yet
                      </h3>
                      <p className="text-[#a5a5a5] mb-4">
                        Go to Voice Agent Dashboard to create your first agent
                      </p>
                    </div>
                  ) : (
                    <div className="grid md:grid-cols-2 gap-6">
                      {agents.map((agent) => {
                        // Use actual status from backend
                        const isActive = agent.status === 'ACTIVE';
                        const displayStatus = isActive ? 'active' : 'inactive';

                        return (
                          <div
                            key={agent.id}
                            className="border border-[#e0ddcc] rounded-lg p-6 hover:shadow-md transition-shadow"
                          >
                            <div className="flex items-start justify-between mb-4">
                              <h3 className="text-lg font-semibold text-[#3b3b3b]">
                                {agent.name}
                              </h3>
                              <span
                                className={`px-2 py-1 rounded-full text-xs font-medium ${
                                  isActive
                                    ? 'bg-green-100 text-green-600'
                                    : 'bg-gray-100 text-gray-600'
                                }`}
                              >
                                {displayStatus}
                              </span>
                            </div>
                            <div
                              onClick={() => handleEditGreeting(agent)}
                              className="text-[#a5a5a5] text-sm mb-4 line-clamp-2 cursor-pointer hover:text-[#E5A303] transition-colors p-2 -m-2 rounded hover:bg-[#f8f3e0] flex items-start gap-2"
                              title="Click to edit greeting"
                            >
                              <span className="flex-1">{agent.greeting}</span>
                              <svg
                                className="w-4 h-4 text-[#a5a5a5] hover:text-[#E5A303] flex-shrink-0 mt-0.5"
                                fill="none"
                                stroke="currentColor"
                                viewBox="0 0 24 24"
                              >
                                <path
                                  strokeLinecap="round"
                                  strokeLinejoin="round"
                                  strokeWidth={2}
                                  d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z"
                                />
                              </svg>
                            </div>
                            <div className="mb-4 p-3 bg-[#f8f3e0] rounded-lg">
                              <div className="flex items-center justify-between">
                                <div className="flex-1">
                                  <p className="text-xs text-[#a5a5a5] mb-1">
                                    Phone Number:
                                  </p>
                                  <p className="text-sm font-medium text-[#3b3b3b]">
                                    {agent.phoneNumber || '+19785612787'}
                                  </p>
                                </div>
                                <button
                                  onClick={(e) => {
                                    e.stopPropagation();
                                    navigator.clipboard.writeText(
                                      agent.phoneNumber || '+19785612787'
                                    );
                                    // TODO: Show success toast
                                  }}
                                  className="ml-3 p-2 text-[#E5A303] hover:bg-[#E5A303] hover:text-white rounded-lg transition-colors"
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
                            {/* Voice Settings */}
                            <div className="mb-4 space-y-3">
                              <div>
                                <label
                                  htmlFor={`voice-${agent.id}`}
                                  className="block text-xs font-medium text-[#3b3b3b] mb-1"
                                >
                                  Voice
                                </label>
                                <select
                                  id={`voice-${agent.id}`}
                                  value={
                                    agent.elevenLabs?.voiceId ||
                                    ELEVENLABS_VOICES[0].id
                                  }
                                  onChange={(e) => {
                                    handleUpdateAgentSettings(agent.id, {
                                      voiceId: e.target.value,
                                    });
                                  }}
                                  className="w-full px-3 py-2 text-sm border border-[#e0ddcc] rounded-lg focus:ring-2 focus:ring-[#E5A303] focus:border-transparent outline-none bg-white"
                                >
                                  {ELEVENLABS_VOICES.map((voice) => (
                                    <option key={voice.id} value={voice.id}>
                                      {voice.name}
                                    </option>
                                  ))}
                                </select>
                              </div>
                              <div>
                                <label
                                  htmlFor={`duration-${agent.id}`}
                                  className="block text-xs font-medium text-[#3b3b3b] mb-1"
                                >
                                  Max Call Duration (minutes)
                                </label>
                                <input
                                  type="number"
                                  id={`duration-${agent.id}`}
                                  min="1"
                                  max="180"
                                  value={
                                    agent.settings?.maxSingleCallDuration || 30
                                  }
                                  onChange={(e) => {
                                    const value =
                                      parseInt(e.target.value, 10) || 30;
                                    handleUpdateAgentSettings(agent.id, {
                                      maxSingleCallDuration: value,
                                    });
                                  }}
                                  className="w-full px-3 py-2 text-sm border border-[#e0ddcc] rounded-lg focus:ring-2 focus:ring-[#E5A303] focus:border-transparent outline-none"
                                />
                              </div>
                            </div>
                            <div className="flex items-center justify-between mt-4">
                              <div className="text-xs text-[#a5a5a5]">
                                Created{' '}
                                {new Date(agent.createdAt).toLocaleDateString()}
                              </div>
                              <button
                                onClick={(e) => {
                                  e.stopPropagation();
                                  handleDeleteAgent(agent);
                                }}
                                className="px-3 py-1.5 text-sm text-red-600 hover:text-red-700 hover:bg-red-50 rounded-lg transition-colors border border-red-200 hover:border-red-300"
                              >
                                Delete
                              </button>
                            </div>
                          </div>
                        );
                      })}
                    </div>
                  )}
                </div>
              )}

              {activeTab === 'billing' && (
                <div className="space-y-6">
                  <div>
                    <h3 className="text-lg font-semibold text-[#3b3b3b] mb-4">
                      Usage This Month
                    </h3>
                    {isLoadingBilling ? (
                      <div className="text-center py-8">
                        <div className="inline-block animate-spin rounded-full h-6 w-6 border-b-2 border-[#E5A303]"></div>
                        <p className="mt-2 text-sm text-[#a5a5a5]">Loading billing data...</p>
                      </div>
                    ) : currentMonthSummary ? (
                      <div className="grid md:grid-cols-3 gap-4">
                        <div className="text-center p-4 bg-white border border-[#e0ddcc] rounded-lg">
                          <div className="text-2xl font-bold text-[#3b3b3b] mb-1">
                            {currentMonthSummary.callCount}
                          </div>
                          <div className="text-sm text-[#a5a5a5]">
                            Total Calls
                          </div>
                        </div>
                        <div className="text-center p-4 bg-white border border-[#e0ddcc] rounded-lg">
                          <div className="text-2xl font-bold text-[#3b3b3b] mb-1">
                            {currentMonthSummary.totalUsage} min
                          </div>
                          <div className="text-sm text-[#a5a5a5]">Minutes Used</div>
                        </div>
                        <div className="text-center p-4 bg-white border border-[#e0ddcc] rounded-lg">
                          <div className="text-2xl font-bold text-[#3b3b3b] mb-1">
                            ${currentMonthSummary.totalCost.toFixed(2)}
                          </div>
                          <div className="text-sm text-[#a5a5a5]">Total Cost</div>
                        </div>
                      </div>
                    ) : (
                      <div className="text-center py-8 text-[#a5a5a5]">
                        No billing data available for this month
                      </div>
                    )}
                  </div>

                  {/* View Billing History Button */}
                  <div className="mt-6">
                    <button
                      onClick={() => setShowBillingHistory(true)}
                      className="w-full bg-[#E5A303] hover:bg-[#d49402] text-white font-semibold py-3 px-6 rounded-lg transition-colors flex items-center justify-center space-x-2"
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
                          d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2m-3 7h3m-3 4h3m-6-4h.01M9 16h.01"
                        />
                      </svg>
                      <span>View Billing History</span>
                    </button>
                  </div>
                </div>
              )}
            </div>
          </div>
        </div>
      </div>

      {/* Billing Call History Modal */}
      {showBillingHistory && (
        <BillingCallHistory
          isOpen={showBillingHistory}
          onClose={() => setShowBillingHistory(false)}
        />
      )}

      {/* Edit Greeting Modal */}
      {editingAgent && (
        <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
          <div className="bg-white rounded-2xl p-8 max-w-md mx-4 shadow-2xl w-full">
            <h3 className="text-2xl font-bold text-[#3b3b3b] mb-6">
              Edit Greeting for {editingAgent?.name || 'Agent'}
            </h3>
            <div className="space-y-4">
              <div>
                <label
                  htmlFor="editGreeting"
                  className="block text-sm font-medium text-[#3b3b3b] mb-2"
                >
                  Greeting Message
                </label>
                <textarea
                  id="editGreeting"
                  value={editGreeting}
                  onChange={(e) => setEditGreeting(e.target.value)}
                  placeholder="e.g., Hello! Thank you for calling [Your Business Name]. How can I help you today?"
                  rows={4}
                  className="w-full px-4 py-3 border border-[#e0ddcc] rounded-lg focus:ring-2 focus:ring-[#E5A303] focus:border-transparent outline-none text-[#3b3b3b] placeholder-[#a5a5a5] resize-none"
                  required
                />
              </div>
              <div className="flex space-x-4">
                <button
                  onClick={handleCloseEditModal}
                  disabled={isSaving}
                  className="flex-1 px-6 py-3 border border-[#e0ddcc] text-[#3b3b3b] rounded-lg hover:bg-[#f8f3e0] transition-colors disabled:opacity-50"
                >
                  Cancel
                </button>
                <button
                  onClick={handleSaveGreeting}
                  disabled={isSaving || !editGreeting.trim()}
                  className="flex-1 px-6 py-3 bg-[#E5A303] hover:bg-[#d49402] text-white rounded-lg transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
                >
                  {isSaving ? 'Saving...' : 'Save'}
                </button>
              </div>
            </div>
          </div>
        </div>
      )}

      {/* Delete Confirmation Modal */}
      {deletingAgent && (
        <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
          <div className="bg-white rounded-2xl p-8 max-w-md mx-4 shadow-2xl w-full">
            <h3 className="text-2xl font-bold text-[#3b3b3b] mb-4">
              Delete Agent
            </h3>
            <p className="text-[#a5a5a5] mb-6">
              Are you sure you want to delete{' '}
              <strong className="text-[#3b3b3b]">{deletingAgent?.name || 'this agent'}</strong>?
              This action cannot be undone. The agent will be deactivated and
              recurring billing will be stopped if this is your last active
              agent.
            </p>
            <div className="flex space-x-4">
              <button
                onClick={handleCloseDeleteModal}
                disabled={isDeleting}
                className="flex-1 px-6 py-3 border border-[#e0ddcc] text-[#3b3b3b] rounded-lg hover:bg-[#f8f3e0] transition-colors disabled:opacity-50"
              >
                Cancel
              </button>
              <button
                onClick={handleConfirmDelete}
                disabled={isDeleting}
                className="flex-1 px-6 py-3 bg-red-600 hover:bg-red-700 text-white rounded-lg transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
              >
                {isDeleting ? 'Deleting...' : 'Delete'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

export default UserProfile;
