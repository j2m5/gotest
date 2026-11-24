INSERT INTO ability_ranks (ability_id, rank, required_level, damage, mp_cost)
SELECT id, 2, 20, 34, 12
FROM abilities
WHERE code IN (
    'sith_warrior_force_scream', 'jedi_knight_blade_storm',
    'sith_inquisitor_shock', 'jedi_consular_project',
    'imperial_agent_fragmentation_grenade', 'smuggler_thermal_grenade',
    'bounty_hunter_missile_blast', 'trooper_explosive_round'
)
ON CONFLICT (ability_id, rank) DO NOTHING;
