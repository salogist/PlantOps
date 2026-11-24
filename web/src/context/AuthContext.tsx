import React, { createContext, useCallback, useContext, useEffect, useState } from 'react';
import { api, getStoredToken, setStoredToken } from '../api/client';
import type { Facility, Membership, Organization, User } from '../types/api';

interface AuthContextValue {
  user: User | null;
  memberships: Membership[];
  organizations: Organization[];
  facilities: Facility[];
  activeOrg: Organization | null;
  activeFacility: Facility | null;
  loading: boolean;
  setActiveFacility: (facility: Facility) => void;
  login: (email: string, password: string) => Promise<void>;
  register: (payload: {
    email: string;
    password: string;
    full_name: string;
    organization_name: string;
    facility_name: string;
    facility_code: string;
    facility_time_zone: string;
  }) => Promise<void>;
  logout: () => Promise<void>;
  refreshFacilities: () => Promise<void>;
}

const AuthContext = createContext<AuthContextValue | null>(null);

export const AuthProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [user, setUser] = useState<User | null>(null);
  const [memberships, setMemberships] = useState<Membership[]>([]);
  const [organizations, setOrganizations] = useState<Organization[]>([]);
  const [facilities, setFacilities] = useState<Facility[]>([]);
  const [activeOrg, setActiveOrg] = useState<Organization | null>(null);
  const [activeFacility, setActiveFacilityState] = useState<Facility | null>(null);
  const [loading, setLoading] = useState(true);

  const loadWorkspace = useCallback(async () => {
    try {
      const me = await api.auth.me();
      setUser(me.user);
      setMemberships(me.memberships || []);

      const orgRes = await api.organizations.list();
      const orgs = orgRes.items || [];
      setOrganizations(orgs);

      if (orgs.length > 0) {
        const org = orgs[0];
        setActiveOrg(org);
        const facRes = await api.facilities.list(org.id);
        const facs = facRes.items || [];
        setFacilities(facs);

        const savedFacId = localStorage.getItem('plantops_facility_id');
        const matched = facs.find((f) => f.id === savedFacId) || facs[0] || null;
        setActiveFacilityState(matched);
      }
    } catch {
      setUser(null);
      setMemberships([]);
      setOrganizations([]);
      setFacilities([]);
      setActiveOrg(null);
      setActiveFacilityState(null);
      setStoredToken(null);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    if (getStoredToken()) {
      loadWorkspace();
    } else {
      // Also check if cookie session exists
      loadWorkspace();
    }
  }, [loadWorkspace]);

  const setActiveFacility = (facility: Facility) => {
    setActiveFacilityState(facility);
    localStorage.setItem('plantops_facility_id', facility.id);
  };

  const login = async (email: string, password: string) => {
    const res = await api.auth.login({ email, password });
    setStoredToken(res.token);
    await loadWorkspace();
  };

  const register = async (payload: {
    email: string;
    password: string;
    full_name: string;
    organization_name: string;
    facility_name: string;
    facility_code: string;
    facility_time_zone: string;
  }) => {
    const res = await api.auth.register(payload);
    setStoredToken(res.token);
    await loadWorkspace();
  };

  const logout = async () => {
    try {
      await api.auth.logout();
    } finally {
      setStoredToken(null);
      localStorage.removeItem('plantops_facility_id');
      setUser(null);
      setMemberships([]);
      setOrganizations([]);
      setFacilities([]);
      setActiveOrg(null);
      setActiveFacilityState(null);
    }
  };

  const refreshFacilities = async () => {
    if (!activeOrg) return;
    const facRes = await api.facilities.list(activeOrg.id);
    const facs = facRes.items || [];
    setFacilities(facs);
    if (!activeFacility && facs.length > 0) {
      setActiveFacilityState(facs[0]);
    }
  };

  return (
    <AuthContext.Provider
      value={{
        user,
        memberships,
        organizations,
        facilities,
        activeOrg,
        activeFacility,
        loading,
        setActiveFacility,
        login,
        register,
        logout,
        refreshFacilities,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
};

export function useAuth() {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error('useAuth must be used inside AuthProvider');
  return ctx;
}
