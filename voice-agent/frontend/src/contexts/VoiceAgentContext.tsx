import React, { createContext, useContext, useState, useEffect, useCallback, ReactNode } from 'react';
import { voiceAgentRpc, Agent, CallRecord, User } from '../api/voiceAgentRpc';

interface VoiceAgentContextType {
  // Data
  agents: Agent[];
  allCallRecords: CallRecord[];
  userData: User | null;
  
  // Loading states
  isLoadingAgents: boolean;
  isLoadingCalls: boolean;
  isLoadingUser: boolean;
  
  // Actions
  refreshAgents: () => Promise<void>;
  refreshCalls: () => Promise<void>;
  refreshUser: () => Promise<void>;
  refreshAll: () => Promise<void>;
  
  // Cache control
  clearCache: () => void;
}

const VoiceAgentContext = createContext<VoiceAgentContextType | undefined>(undefined);

export const useVoiceAgent = () => {
  const context = useContext(VoiceAgentContext);
  if (!context) {
    throw new Error('useVoiceAgent must be used within VoiceAgentProvider');
  }
  return context;
};

interface VoiceAgentProviderProps {
  children: ReactNode;
}

export const VoiceAgentProvider: React.FC<VoiceAgentProviderProps> = ({ children }) => {
  const [agents, setAgents] = useState<Agent[]>([]);
  const [allCallRecords, setAllCallRecords] = useState<CallRecord[]>([]);
  const [userData, setUserData] = useState<User | null>(null);
  
  // Track if data has been loaded at least once
  const [hasLoadedAgents, setHasLoadedAgents] = useState(false);
  const [hasLoadedCalls, setHasLoadedCalls] = useState(false);
  
  // Loading states - start as true initially since we'll load on mount
  const [isLoadingAgents, setIsLoadingAgents] = useState(true);
  const [isLoadingCalls, setIsLoadingCalls] = useState(false);
  const [isLoadingUser, setIsLoadingUser] = useState(true);

  // Load user data
  const refreshUser = useCallback(async () => {
    setIsLoadingUser(true);
    try {
      const userResponse = await voiceAgentRpc.getCurrentUser();
      if (userResponse.users && userResponse.users.length > 0) {
        setUserData(userResponse.users[0]);
      }
    } catch (error) {
      console.error('Failed to load user data:', error);
    } finally {
      setIsLoadingUser(false);
    }
  }, []);

  // Load agents
  const refreshAgents = useCallback(async () => {
    setIsLoadingAgents(true);
    try {
      const agentsResponse = await voiceAgentRpc.listAgents();
      const loadedAgents = agentsResponse.agents || [];
      
      // Sort agents by creation date (newest first)
      const sortedAgents = [...loadedAgents].sort((a, b) => {
        const dateA = new Date(a.createdAt).getTime();
        const dateB = new Date(b.createdAt).getTime();
        return dateB - dateA;
      });
      
      setAgents(sortedAgents);
      // Mark as loaded even if no agents found
      setHasLoadedAgents(true);
    } catch (error) {
      console.error('Failed to load agents:', error);
      // Mark as loaded even on error (to prevent infinite loading)
      setHasLoadedAgents(true);
    } finally {
      setIsLoadingAgents(false);
    }
  }, []);

  // Load calls for all agents
  const refreshCalls = useCallback(async () => {
    if (agents.length === 0) {
      // If no agents, wait for agents to load first
      return;
    }
    
    setIsLoadingCalls(true);
    try {
      // Load calls for all agents in parallel
      const CALLS_PER_AGENT = 50;
      const FIRST_PAGE = 1;
      const callPromises = agents.map(agent =>
        voiceAgentRpc.listCalls(agent.id, FIRST_PAGE, CALLS_PER_AGENT)
          .then(response => ({ agentId: agent.id, response }))
          .catch(error => {
            console.error(`Failed to load calls for agent ${agent.id}:`, error);
            return { agentId: agent.id, response: { items: [] } };
          })
      );

      const callResults = await Promise.all(callPromises);

      // Combine all calls from all agents
      let allCallsData: CallRecord[] = [];
      callResults.forEach(({ response }) => {
        if (response?.items && Array.isArray(response.items)) {
          allCallsData = allCallsData.concat(response.items);
        }
      });

      // Sort by creation date (newest first)
      allCallsData.sort((a, b) => {
        const timeA = new Date(a.createdAt).getTime();
        const timeB = new Date(b.createdAt).getTime();
        return timeB - timeA;
      });

      setAllCallRecords(allCallsData);
      setHasLoadedCalls(true);
    } catch (error) {
      console.error('Failed to load calls:', error);
    } finally {
      setIsLoadingCalls(false);
    }
  }, [agents]);

  // Refresh all data
  const refreshAll = useCallback(async () => {
    await Promise.all([
      refreshUser(),
      refreshAgents(),
    ]);
    // Calls will be refreshed after agents are loaded
  }, [refreshUser, refreshAgents]);

  // Clear cache
  const clearCache = useCallback(() => {
    setAgents([]);
    setAllCallRecords([]);
    setUserData(null);
    setHasLoadedAgents(false);
    setHasLoadedCalls(false);
  }, []);

  // Load data on mount - always run once
  useEffect(() => {
    // Load user and agents in parallel on initial mount
    refreshUser();
    refreshAgents();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []); // Empty deps - only run on mount

  // Load calls after agents are loaded
  useEffect(() => {
    // Load calls when:
    // 1. Agents have finished loading
    // 2. We haven't loaded calls yet
    // 3. We're not currently loading
    if (hasLoadedAgents && !isLoadingCalls && !hasLoadedCalls) {
      if (agents.length > 0) {
        // Load calls for agents
        refreshCalls();
      } else {
        // No agents, mark as loaded with empty array
        setHasLoadedCalls(true);
        setAllCallRecords([]);
      }
    }
  }, [hasLoadedAgents, agents, hasLoadedCalls, isLoadingCalls, refreshCalls]);

  const value: VoiceAgentContextType = {
    agents,
    allCallRecords,
    userData,
    isLoadingAgents,
    isLoadingCalls,
    isLoadingUser,
    refreshAgents,
    refreshCalls,
    refreshUser,
    refreshAll,
    clearCache,
  };

  return (
    <VoiceAgentContext.Provider value={value}>
      {children}
    </VoiceAgentContext.Provider>
  );
};

