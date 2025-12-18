import React, { useState, useEffect } from 'react';
import { useNavigate, useLocation, useParams } from 'react-router-dom';
import { voiceAgentRpc, TranscriptItem, CallSummary } from '../api/voiceAgentRpc';

interface CallDetails {
  id: string;
  title: string;
  date: string;
  time: string;
  duration: string;
  type: 'inbound' | 'outbound';
  status: 'completed' | 'missed' | 'in-progress';
  phoneNumber: string;
  transcript: string;
  summary: string;
  keyPoints: string[];
  sentiment: 'positive' | 'neutral' | 'negative';
  tags: string[];
}

const CallHistory: React.FC = () => {
  const navigate = useNavigate();
  const location = useLocation();
  const { callId } = useParams<{ callId: string }>();
  const [callData, setCallData] = useState<CallDetails | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [transcript, setTranscript] = useState<string>('');
  const [transcriptItems, setTranscriptItems] = useState<TranscriptItem[]>([]);
  const [callSummary, setCallSummary] = useState<CallSummary | null>(null);
  const [isClearingSummary, setIsClearingSummary] = useState(false);
  const [isGeneratingSummary, setIsGeneratingSummary] = useState(false);

  useEffect(() => {
    const loadCallData = async () => {
      try {
        setIsLoading(true);

        // Try to get from navigation state first
        const stateCall = location.state?.call as CallDetails;
        if (stateCall) {
          setCallData(stateCall);
        } else if (callId) {
          // Fetch from backend
          const response = await voiceAgentRpc.getCall(callId);
          const call = response.call;

          // Convert to CallDetails format
          const durationSec = call.durationSec || 0;
          const duration = Math.floor(durationSec / 60);
          const seconds = durationSec % 60;
          const durationStr = `${duration}:${seconds
            .toString()
            .padStart(2, '0')}`;

          setCallData({
            id: call.id,
            title: call.from || 'Call',
            date: new Date(call.createdAt).toLocaleDateString(),
            time: new Date(call.createdAt).toLocaleTimeString(),
            duration: durationStr,
            type: call.direction === 'IN' ? 'inbound' : 'outbound',
            status: call.status.toLowerCase() as
              | 'completed'
              | 'missed'
              | 'in-progress',
            phoneNumber: call.from,
            transcript: '',
            summary: call.summaryText || 'No summary available yet',
            keyPoints: [],
            sentiment: 'neutral',
            tags: [],
          });
        }

        // Always load transcript items and summary (whether from state or backend)
        if (callId) {
          try {
            // Load transcript
            console.log('Loading transcript for callId:', callId);
            const transcriptResponse = await voiceAgentRpc.listTranscriptItems(
              callId
            );
            console.log('Transcript response:', transcriptResponse);

            if (
              transcriptResponse?.items &&
              transcriptResponse.items.length > 0
            ) {
              console.log(
                'Found transcript items:',
                transcriptResponse.items.length
              );
              setTranscriptItems(transcriptResponse.items);
              
              // Format transcript items as conversation for backward compatibility
              const formattedTranscript = transcriptResponse.items
                .map((item) => `${item.speaker}: ${item.text}`)
                .join('\n\n');
              setTranscript(formattedTranscript);
              console.log('Transcript loaded successfully');
            } else {
              console.log('No transcript items found');
            }

            // Load existing summary
            try {
              const summaryResponse = await voiceAgentRpc.getCallSummary(callId);
              console.log('Summary response:', summaryResponse);
              if (summaryResponse && summaryResponse.text) {
                // Process the summary text if it's in JSON format
                let processedSummary = { ...summaryResponse };
                if (summaryResponse.text.includes('```json')) {
                  try {
                    // Extract JSON from markdown code block
                    const jsonMatch = summaryResponse.text.match(/```json\s*(\{[\s\S]*?\})\s*```/);
                    if (jsonMatch) {
                      const parsed = JSON.parse(jsonMatch[1]);
                      if (parsed.summary) {
                        processedSummary.text = parsed.summary;
                      }
                    }
                  } catch (error) {
                    console.log('Failed to parse JSON summary, using raw text');
                  }
                }
                setCallSummary(processedSummary);
                console.log('Call summary loaded:', processedSummary);
              } else {
                console.log('Summary response exists but no text:', summaryResponse);
                setCallSummary(null);
              }
            } catch (error) {
              console.log('No existing summary found:', error);
              setCallSummary(null);
            }
          } catch (error) {
            console.error('Failed to load transcript:', error);
          }
        }
      } catch (error) {
        console.error('Failed to load call data:', error);
      } finally {
        setIsLoading(false);
      }
    };

    loadCallData();
  }, [callId, location.state]);

  const handleBack = () => {
    // Get return path from navigation state, fallback to dashboard
    const returnTo = location.state?.from || '/voice-agent-main';
    navigate(returnTo);
  };

  const handleClearSummary = async () => {
    if (!callId) return;
    
    if (!window.confirm('Are you sure you want to clear this summary? This action cannot be undone.')) {
      return;
    }
    
    try {
      setIsClearingSummary(true);
      console.log('Clearing summary for callId:', callId);
      
      const response = await voiceAgentRpc.deleteCallSummary(callId);
      console.log('Summary cleared:', response);
      
      if (response.success) {
        setCallSummary(null);
        console.log('Summary cleared successfully');
      }
    } catch (error: any) {
      console.error('Failed to clear summary:', error);
      
      // Extract detailed error message
      let errorMessage = 'Failed to clear summary. Please try again.';
      if (error?.message) {
        errorMessage = `Failed to clear summary: ${error.message}`;
      } else if (error?.error?.message) {
        errorMessage = `Failed to clear summary: ${error.error.message}`;
      } else if (error?.response?.data?.error?.message) {
        errorMessage = `Failed to clear summary: ${error.response.data.error.message}`;
      }
      
      alert(errorMessage);
    } finally {
      setIsClearingSummary(false);
    }
  };

  const handleGenerateSummary = async () => {
    if (!callId) return;
    
    try {
      setIsGeneratingSummary(true);
      console.log('Generating summary for callId:', callId);
      
      const response = await voiceAgentRpc.summarizeCall(callId);
      console.log('Summary generation started:', response);
      
      // Wait a bit for the summary to be generated, then reload it
      // Poll for the summary with a timeout
      let attempts = 0;
      const maxAttempts = 30; // 30 seconds max wait
      const pollInterval = 1000; // 1 second
      
      while (attempts < maxAttempts) {
        await new Promise(resolve => setTimeout(resolve, pollInterval));
        
        try {
          const summary = await voiceAgentRpc.getCallSummary(callId);
          if (summary && summary.text) {
            // Process the summary text if it's in JSON format
            let processedSummary = { ...summary };
            if (summary.text.includes('```json')) {
              try {
                const jsonMatch = summary.text.match(/```json\s*(\{[\s\S]*?\})\s*```/);
                if (jsonMatch) {
                  const parsed = JSON.parse(jsonMatch[1]);
                  if (parsed.summary) {
                    processedSummary.text = parsed.summary;
                  }
                }
              } catch (error) {
                console.log('Failed to parse JSON summary, using raw text');
              }
            }
            setCallSummary(processedSummary);
            console.log('Summary generated successfully');
            return;
          }
        } catch (error) {
          // Summary not ready yet, continue polling
        }
        
        attempts++;
      }
      
      // If we get here, summary generation might still be in progress
      alert('Summary generation started. Please refresh the page in a few moments to see the summary.');
    } catch (error: any) {
      console.error('Failed to generate summary:', error);
      
      // Extract detailed error message
      let errorMessage = 'Failed to generate summary. Please try again.';
      if (error?.message) {
        errorMessage = `Failed to generate summary: ${error.message}`;
      } else if (error?.error?.message) {
        errorMessage = `Failed to generate summary: ${error.error.message}`;
      } else if (error?.response?.data?.error?.message) {
        errorMessage = `Failed to generate summary: ${error.response.data.error.message}`;
      }
      
      alert(errorMessage);
    } finally {
      setIsGeneratingSummary(false);
    }
  };


  if (isLoading) {
    return (
      <div className="min-h-screen bg-gradient-to-br from-[#f9f7f4] to-[#f5f2ed] flex items-center justify-center">
        <div className="text-center">
          <div className="w-8 h-8 border-4 border-[#E5A303] border-t-transparent rounded-full animate-spin mx-auto mb-4"></div>
          <p className="text-[#3b3b3b]">Loading call details...</p>
        </div>
      </div>
    );
  }

  if (!callData) {
    return (
      <div className="min-h-screen bg-gradient-to-br from-[#f9f7f4] to-[#f5f2ed] flex items-center justify-center">
        <div className="text-center">
          <p className="text-[#3b3b3b] mb-4">Call not found</p>
          <button
            onClick={handleBack}
            className="bg-[#E5A303] hover:bg-[#d49402] text-white font-semibold py-2 px-6 rounded-lg"
          >
            Back to Dashboard
          </button>
        </div>
      </div>
    );
  }

  const getSentimentColor = (sentiment: string) => {
    switch (sentiment) {
      case 'positive':
        return 'text-green-600 bg-green-100';
      case 'negative':
        return 'text-red-600 bg-red-100';
      default:
        return 'text-gray-600 bg-gray-100';
    }
  };

  const getSentimentIcon = (sentiment: string) => {
    switch (sentiment) {
      case 'positive':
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
              d="M14.828 14.828a4 4 0 01-5.656 0M9 10h.01M15 10h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
            />
          </svg>
        );
      case 'negative':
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
              d="M9.172 16.172a4 4 0 015.656 0M9 12h.01M15 12h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
            />
          </svg>
        );
      default:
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
              d="M20 12H4"
            />
          </svg>
        );
    }
  };

  return (
    <div className="min-h-screen bg-gradient-to-br from-[#f9f7f4] to-[#f5f2ed]">
      {/* Header */}
      <div className="bg-white shadow-sm border-b border-[#e0ddcc]">
        <div className="container mx-auto px-4 py-4">
          <div className="flex items-center justify-between">
            <div className="flex items-center space-x-4">
              <button
                onClick={handleBack}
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
                Call Details
              </h1>
            </div>
            <div className="flex items-center space-x-4">
              <span
                className={`px-3 py-1 rounded-full text-sm font-medium flex items-center space-x-1 ${getSentimentColor(
                  callData.sentiment
                )}`}
              >
                {getSentimentIcon(callData.sentiment)}
                <span className="capitalize">{callData.sentiment}</span>
              </span>
              <span className="px-3 py-1 bg-[#E5A303] text-white rounded-full text-sm font-medium">
                {callData.status.replace('-', ' ')}
              </span>
            </div>
          </div>
        </div>
      </div>

      <div className="container mx-auto px-4 py-8 bg-transparent">
        <div className="max-w-4xl mx-auto">
          {/* Call Info Card */}
          <div className="bg-white rounded-lg shadow-sm border border-[#e0ddcc] p-6 mb-6">
            <div className="flex items-start justify-between mb-4">
              <div>
                <h2 className="text-2xl font-bold text-[#3b3b3b] mb-2">
                  {callData.title}
                </h2>
                <div className="flex items-center space-x-6 text-[#a5a5a5]">
                  <div className="flex items-center space-x-2">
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
                        d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z"
                      />
                    </svg>
                    <span>
                      {callData.date} at {callData.time}
                    </span>
                  </div>
                  <div className="flex items-center space-x-2">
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
                    <span>Duration: {callData.duration}</span>
                  </div>
                  <div className="flex items-center space-x-2">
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
                        d="M3 5a2 2 0 012-2h3.28a1 1 0 01.948.684l1.498 4.493a1 1 0 01-.502 1.21l-2.257 1.13a11.042 11.042 0 005.516 5.516l1.13-2.257a1 1 0 011.21-.502l4.493 1.498a1 1 0 01.684.949V19a2 2 0 01-2 2h-1C9.716 21 3 14.284 3 6V5z"
                      />
                    </svg>
                    <span>{callData.phoneNumber}</span>
                  </div>
                </div>
              </div>
              <div className="text-right">
                <span
                  className={`px-3 py-1 rounded-full text-sm font-medium ${
                    callData.type === 'inbound'
                      ? 'bg-green-100 text-green-600'
                      : 'bg-blue-100 text-blue-600'
                  }`}
                >
                  {callData.type === 'inbound' ? 'Inbound' : 'Outbound'}
                </span>
              </div>
            </div>

            {/* Tags */}
            <div className="flex flex-wrap gap-2">
              {(callData.tags || []).map((tag, index) => (
                <span
                  key={index}
                  className="px-3 py-1 bg-[#f8f3e0] text-[#3b3b3b] rounded-full text-sm"
                >
                  {tag}
                </span>
              ))}
            </div>
          </div>

          {/* Summary Card */}
          <div className="bg-white rounded-lg shadow-sm border border-[#e0ddcc] p-6 mb-6">
            <div className="flex items-center justify-between mb-4">
              <h3 className="text-xl font-semibold text-[#3b3b3b]">
                Call Summary
              </h3>
              {/* Clear Summary Button - only show if summary exists */}
              {callSummary && callSummary.text && callSummary.text.trim() && (
                <button
                  onClick={handleClearSummary}
                  disabled={isClearingSummary}
                  className="bg-red-500 hover:bg-red-600 text-white font-semibold py-2 px-4 rounded-lg transition-colors disabled:opacity-50 disabled:cursor-not-allowed flex items-center space-x-2"
                >
                  {isClearingSummary ? (
                    <>
                      <div className="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin"></div>
                      <span>Clearing...</span>
                    </>
                  ) : (
                    <>
                      <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
                      </svg>
                      <span>Clear</span>
                    </>
                  )}
                </button>
              )}
            </div>
            
            {callSummary && callSummary.text && callSummary.text.trim() ? (
              <div className="space-y-4">
                <p className="text-[#3b3b3b] leading-relaxed">{callSummary.text}</p>
                
                {/* Extracted Entities */}
                {((callSummary.summary?.names && callSummary.summary.names.length > 0) || 
                  (callSummary.summary?.dates && callSummary.summary.dates.length > 0) || 
                  (callSummary.summary?.amounts && callSummary.summary.amounts.length > 0)) && (
                  <div className="bg-[#f8f3e0] rounded-lg p-4 mt-4">
                    <h4 className="font-semibold text-[#3b3b3b] mb-3">Key Information</h4>
                    <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                      {callSummary.summary?.names && callSummary.summary.names.length > 0 && (
                        <div>
                          <h5 className="font-medium text-[#3b3b3b] mb-2">Names</h5>
                          <div className="flex flex-wrap gap-1">
                            {callSummary.summary.names.map((name, index) => (
                              <span key={index} className="px-2 py-1 bg-blue-100 text-blue-800 rounded text-sm">
                                {name}
                              </span>
                            ))}
                          </div>
                        </div>
                      )}
                      
                      {callSummary.summary?.dates && callSummary.summary.dates.length > 0 && (
                        <div>
                          <h5 className="font-medium text-[#3b3b3b] mb-2">Dates</h5>
                          <div className="flex flex-wrap gap-1">
                            {callSummary.summary.dates.map((date, index) => (
                              <span key={index} className="px-2 py-1 bg-green-100 text-green-800 rounded text-sm">
                                {date}
                              </span>
                            ))}
                          </div>
                        </div>
                      )}
                      
                      {callSummary.summary?.amounts && callSummary.summary.amounts.length > 0 && (
                        <div>
                          <h5 className="font-medium text-[#3b3b3b] mb-2">Amounts</h5>
                          <div className="flex flex-wrap gap-1">
                            {callSummary.summary.amounts.map((amount, index) => (
                              <span key={index} className="px-2 py-1 bg-yellow-100 text-yellow-800 rounded text-sm">
                                {amount.currency} {amount.value}
                              </span>
                            ))}
                          </div>
                        </div>
                      )}
                    </div>
                  </div>
                )}
                
                <div className="text-sm text-[#a5a5a5] mt-4">
                  Confidence: {((callSummary.confidence || 0) * 100).toFixed(1)}% • 
                  Generated: {new Date(callSummary.createdAt).toLocaleString()}
                </div>
              </div>
            ) : transcriptItems.length > 0 ? (
              <div className="text-center py-8">
                <svg className="w-12 h-12 text-[#a5a5a5] mx-auto mb-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
                </svg>
                <p className="text-[#a5a5a5] mb-4">No summary available yet</p>
                <button
                  onClick={handleGenerateSummary}
                  disabled={isGeneratingSummary}
                  className="bg-[#E5A303] hover:bg-[#d49402] text-white font-semibold py-2 px-6 rounded-lg transition-colors disabled:opacity-50 disabled:cursor-not-allowed flex items-center space-x-2 mx-auto"
                >
                  {isGeneratingSummary ? (
                    <>
                      <div className="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin"></div>
                      <span>Generating...</span>
                    </>
                  ) : (
                    <>
                      <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M13 10V3L4 14h7v7l9-11h-7z" />
                      </svg>
                      <span>Generate Summary</span>
                    </>
                  )}
                </button>
              </div>
            ) : (
              <div className="text-center py-8">
                <p className="text-[#a5a5a5]">No transcript available to summarize</p>
              </div>
            )}
          </div>

          {/* Transcript Card */}
          <div className="bg-white rounded-lg shadow-sm border border-[#e0ddcc] p-6">
            <h3 className="text-xl font-semibold text-[#3b3b3b] mb-4">
              Full Transcript
            </h3>
            <div className="bg-[#f8f3e0] rounded-lg p-4 max-h-96 overflow-y-auto">
              {transcriptItems.length > 0 ? (
                <div className="space-y-3">
                  {transcriptItems.map((item, index) => (
                    <div key={item.id || index} className={`flex items-start space-x-3 ${
                      item.speaker === 'CALLER' ? 'flex-row-reverse space-x-reverse' : ''
                    }`}>
                      {/* Speaker Avatar */}
                      <div className={`flex-shrink-0 w-8 h-8 rounded-full flex items-center justify-center text-xs font-semibold ${
                        item.speaker === 'AGENT' 
                          ? 'bg-slate-600 text-white' 
                          : item.speaker === 'CALLER'
                          ? 'bg-blue-500 text-white'
                          : 'bg-gray-500 text-white'
                      }`}>
                        {item.speaker === 'AGENT' ? 'AI' : 
                         item.speaker === 'CALLER' ? 'U' : 'S'}
                      </div>
                      
                      {/* Message Bubble */}
                      <div className="flex-1 max-w-xs lg:max-w-md xl:max-w-lg">
                        <div className={`rounded-lg px-4 py-2 ${
                          item.speaker === 'AGENT'
                            ? 'bg-slate-100 border border-slate-200 text-slate-700'
                            : item.speaker === 'CALLER'
                            ? 'bg-gray-50 border border-gray-100 text-[#3b3b3b]'
                            : 'bg-gray-100 text-gray-600'
                        }`}>
                          <p className="text-sm leading-relaxed">{item.text}</p>
                          <div className="flex items-center justify-between mt-1">
                            <span className={`text-xs ${
                              item.speaker === 'AGENT' ? 'text-slate-500' : 'text-gray-500'
                            }`}>
                              {item.speaker === 'AGENT' ? 'AI Agent' : 
                               item.speaker === 'CALLER' ? 'User' : 'System'}
                            </span>
                            <span className={`text-xs ${
                              item.speaker === 'AGENT' ? 'text-slate-500' : 'text-gray-500'
                            }`}>
                              {new Date(item.tsMs).toLocaleTimeString()}
                            </span>
                          </div>
                        </div>
                      </div>
                    </div>
                  ))}
                </div>
              ) : (
                <div className="text-center py-8">
                  <svg className="w-12 h-12 text-[#a5a5a5] mx-auto mb-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M8 12h.01M12 12h.01M16 12h.01M21 12c0 4.418-4.03 8-9 8a9.863 9.863 0 01-4.255-.949L3 20l1.395-3.72C3.512 15.042 3 13.574 3 12c0-4.418 4.03-8 9-8s9 3.582 9 8z" />
                  </svg>
                  <p className="text-[#a5a5a5] text-center">No transcript available</p>
                  <p className="text-sm text-[#a5a5a5] text-center mt-2">The conversation transcript will appear here once the call is processed</p>
                </div>
              )}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};

export default CallHistory;
