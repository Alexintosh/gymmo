import { useState } from 'react';

// Exercise database with instructions and image URLs
const exerciseDatabase: Record<string, {
  muscles: string;
  setup: string[];
  execution: string[];
  cues: string[];
  image: string;
  video: string;
  progression?: string;
}> = {
  'Low Incline DB Press': {
    muscles: 'Upper chest, shoulders, triceps',
    setup: [
      'Set bench to 15-30° incline (lower = more chest focus)',
      'Sit with dumbbells on thighs, kick them up as you lie back',
      'Plant feet flat, slight arch in lower back',
      'Shoulder blades squeezed together and down'
    ],
    execution: [
      'Start with dumbbells at shoulder level, palms forward',
      'Press up in slight arc until arms extended (don\'t lock)',
      'Lower slowly until upper arms parallel to floor',
      'Keep elbows at 45° angle (arrow shape, not flared)'
    ],
    cues: ['Tuck elbows like an arrow', 'Chest up, shoulders back', 'Control the descent'],
    image: 'https://cdn.muscleandstrength.com/sites/default/files/incline-dumbbell-bench-press.jpg',
    video: 'https://www.youtube.com/watch?v=8iPEnn-ltC8'
  },
  'Goblet Squat': {
    muscles: 'Quads, glutes, core',
    setup: [
      'Hold dumbbell vertically at chest, hands under top of weight',
      'Feet shoulder-width or slightly wider, toes slightly out',
      'Keep dumbbell close to chest throughout'
    ],
    execution: [
      'Brace core, push hips back and bend knees together',
      'Keep chest tall, torso upright as you descend',
      'Squat until thighs parallel or below (elbows inside knees)',
      'Drive through whole foot to stand, squeeze glutes at top'
    ],
    cues: ['Chest up, sit back', 'Knees track over toes', 'Weight in mid-foot to heels'],
    image: 'https://cdn.muscleandstrength.com/sites/default/files/dumbbell-goblet-squat.jpg',
    video: 'https://www.youtube.com/watch?v=MeIiIdhvXT4'
  },
  'DB Romanian Deadlift': {
    muscles: 'Hamstrings, glutes, lower back',
    setup: [
      'Stand hip-width, toes forward (use "hop test" for stance)',
      'Hold dumbbells in front of thighs, slight knee bend',
      'Shoulders back, core braced'
    ],
    execution: [
      'Push hips BACK (not down) while keeping back flat',
      'Slide dumbbells down thighs/shins, staying close',
      'Stop when you feel hamstring stretch (usually mid-shin)',
      'Drive hips forward to stand, squeeze glutes'
    ],
    cues: ['Hips back like closing a door with your butt', 'Flat back always', 'Feel the hamstring stretch'],
    image: 'https://cdn.muscleandstrength.com/sites/default/files/dumbbell-romanian-deadlift.jpg',
    video: 'https://www.youtube.com/watch?v=jEy_czb3RKA'
  },
  'DB RDL (glute focus)': {
    muscles: 'Glutes, hamstrings, lower back',
    setup: [
      'Same as regular RDL - hip-width stance, toes forward',
      'Hold dumbbells in front of thighs'
    ],
    execution: [
      'Push hips back BUT bend knees MORE than regular RDL',
      'This shifts emphasis to glutes over hamstrings',
      'Keep back flat, dumbbells close to legs',
      'Drive through heels, squeeze glutes hard at top'
    ],
    cues: ['More knee bend = more glutes', 'Squeeze glutes at top', 'Think "squat-hinge hybrid"'],
    image: 'https://cdn.muscleandstrength.com/sites/default/files/dumbbell-romanian-deadlift.jpg',
    video: 'https://www.youtube.com/watch?v=jEy_czb3RKA'
  },
  'Cable Row': {
    muscles: 'Lats, rhomboids, rear delts, biceps',
    setup: [
      'Sit tall, feet on platform, knees slightly bent',
      'Grip handle just outside shoulder width',
      'Arms extended, chest up, core braced'
    ],
    execution: [
      'Pull handle to lower chest/upper abs',
      'Lead with elbows, squeeze shoulder blades together',
      'Hold squeeze for 1 second at the back',
      'Control the return, don\'t let weight yank you forward'
    ],
    cues: ['Hands are hooks - pull with elbows', 'Squeeze shoulder blades', 'Stay tall, don\'t round'],
    image: 'https://cdn.muscleandstrength.com/sites/default/files/seated-row.jpg',
    video: 'https://www.youtube.com/watch?v=GZbfZ033f74'
  },
  'Lateral Raise Superset': {
    muscles: 'Side delts, rear delts',
    setup: [
      'Part 1: Sit back against high incline bench',
      'Part 2: Flip chest-down on same bench',
      'Light dumbbells - this burns quickly!'
    ],
    execution: [
      'BACK ON BENCH: Sweep arms in wide "Y" pattern to failure',
      'CHEST DOWN: Raise arms out and slightly back',
      'Lead with elbows, not hands',
      'Control both up AND down'
    ],
    cues: ['Light weight, high reps', 'No swinging or momentum', 'Lead with elbows'],
    image: 'https://cdn.muscleandstrength.com/sites/default/files/dumbbell-lateral-raise.jpg',
    video: 'https://www.youtube.com/watch?v=3VcKaXpzqRo'
  },
  'Neutral Grip Pull-Ups': {
    muscles: 'Lats, biceps, rear delts, core',
    setup: [
      'Grip parallel handles (palms facing each other)',
      'Hang with arms fully extended',
      'Engage core, don\'t swing'
    ],
    execution: [
      'Pull shoulder blades down and back first',
      'Pull elbows down toward your back pockets',
      'Chin over bar (or as high as possible)',
      'Lower with control - don\'t just drop'
    ],
    cues: ['Shoulder blades down first', 'Pull elbows to pockets', 'Control the negative'],
    progression: 'Can\'t do one? Use band assist, or do inverted rows until you build up.',
    image: 'https://cdn.muscleandstrength.com/sites/default/files/neutral-grip-pull-up.jpg',
    video: 'https://www.youtube.com/watch?v=GXVqx9bCzhw'
  },
  'Dead Bug': {
    muscles: 'Deep core, transverse abdominis, hip flexors',
    setup: [
      'Lie on back, press lower back INTO floor',
      'Raise arms straight up (hands over shoulders)',
      'Lift legs to 90° at hip and knee (tabletop)'
    ],
    execution: [
      'Brace core - flatten lower back to floor',
      'Slowly extend opposite arm overhead and leg out',
      'Hover limbs just above floor, don\'t touch',
      'Return with control, switch sides'
    ],
    cues: ['Lower back GLUED to floor', 'Move slow - 3 sec each way', 'Breathe throughout'],
    image: 'https://cdn.muscleandstrength.com/sites/default/files/dead-bug.jpg',
    video: 'https://www.youtube.com/watch?v=I5xbsA71v1g'
  },
  'Arm Superset': {
    muscles: 'Biceps, triceps',
    setup: [
      'Incline bench at 45-60° for curls',
      'Dumbbells appropriate for 8-12 reps'
    ],
    execution: [
      'INCLINE CURLS: Sit back, arms hanging, curl up with control',
      'OVERHEAD EXTENSION: One dumbbell, both hands, lower behind head',
      'Full range of motion on both',
      'No rest between exercises'
    ],
    cues: ['Squeeze at top of curl', 'Elbows stay still on extensions', 'Control the weight'],
    image: 'https://cdn.muscleandstrength.com/sites/default/files/incline-dumbbell-curl.jpg',
    video: 'https://www.youtube.com/watch?v=soxrZlIl35U'
  },
  'Hip Abduction': {
    muscles: 'Glute medius (upper/side glute)',
    setup: [
      'Machine: Sit with pads against outer thighs',
      'Or: Side-lying with resistance band above knees'
    ],
    execution: [
      'Push legs apart against resistance',
      'Squeeze and hold at widest point',
      'Control the return - don\'t let it snap back',
      'Keep back against pad (no arching)'
    ],
    cues: ['Squeeze the "side butt"', 'Slow and controlled', 'Don\'t use momentum'],
    image: 'https://cdn.muscleandstrength.com/sites/default/files/hip-abduction-machine.jpg',
    video: 'https://www.youtube.com/watch?v=pYcpY20QaE8'
  }
};

const WorkoutTracker = () => {
  const [completedSessions, setCompletedSessions] = useState<Record<string, number>>({});
  const [expandedSession, setExpandedSession] = useState<string | null>(null);
  const [exerciseNotes, setExerciseNotes] = useState<Record<string, string>>({});
  const [weights, setWeights] = useState<Record<string, string>>({});
  const [infoModal, setInfoModal] = useState<string | null>(null);

  const sessions = [
    {
      id: 'push-pull-1',
      name: 'Push & Pull A',
      type: 'strength',
      duration: '35-45 min',
      icon: '💪',
      color: '#E8D5B7',
      exercises: [
        { name: 'Low Incline DB Press', sets: 3, reps: '10-15', notes: 'Find your incline angle, tuck elbows slightly' },
        { name: 'Cable Row', sets: 3, reps: '10-15', notes: 'Pull with elbows, squeeze shoulder blades' },
        { name: 'Lateral Raise Superset', sets: 2, reps: '10-20', notes: 'Back on bench → flip chest-down' },
      ]
    },
    {
      id: 'zone2-1',
      name: 'Zone 2 Cardio',
      type: 'cardio-z2',
      duration: '50 min',
      icon: '🚶',
      color: '#B7D5E8',
      description: 'Conversational pace - you should be able to talk',
      options: ['Brisk walk', 'Easy bike', 'Light swim', 'Elliptical']
    },
    {
      id: 'legs-1',
      name: 'Legs & Core',
      type: 'strength',
      duration: '35-45 min',
      icon: '🦵',
      color: '#D5E8B7',
      exercises: [
        { name: 'Goblet Squat', sets: 3, reps: '10-15', notes: 'Work toward half bodyweight for 10 reps' },
        { name: 'DB Romanian Deadlift', sets: 3, reps: '10-15', notes: 'Hip-width stance, hips back, feel hamstrings' },
        { name: 'Dead Bug', sets: 3, reps: '5/side', notes: 'Flatten lower back, opposite arm/leg' },
      ]
    },
    {
      id: 'mobility-1',
      name: 'Mobility Flow',
      type: 'mobility',
      duration: '20-30 min',
      icon: '🧘',
      color: '#E8B7D5',
      description: 'Focus on areas that feel tight',
      movements: ['Hip circles', 'Cat-cow', 'World\'s greatest stretch', '90/90 hip switches', 'Thoracic rotations', 'Shoulder pass-throughs']
    },
    {
      id: 'push-pull-2',
      name: 'Push & Pull B',
      type: 'strength',
      duration: '35-45 min',
      icon: '💪',
      color: '#E8D5B7',
      exercises: [
        { name: 'Low Incline DB Press', sets: 3, reps: '10-15', notes: 'Try slightly heavier than last time' },
        { name: 'Neutral Grip Pull-Ups', sets: 3, reps: '5-8', notes: 'Use band/assist if needed, or inverted rows' },
        { name: 'Arm Superset', sets: 2, reps: '8-12', notes: 'Incline curls + overhead extension' },
      ]
    },
    {
      id: 'vigorous-1',
      name: 'Vigorous Cardio',
      type: 'cardio-vig',
      duration: '25 min',
      icon: '🔥',
      color: '#E8C4B7',
      description: 'Harder effort - breathing heavy, can\'t hold conversation',
      options: ['Intervals on bike', 'Hill sprints', 'Rowing', 'Jump rope circuits', 'Stair climbing']
    },
    {
      id: 'legs-2',
      name: 'Legs & Glutes',
      type: 'strength',
      duration: '35-45 min',
      icon: '🦵',
      color: '#D5E8B7',
      exercises: [
        { name: 'Goblet Squat', sets: 3, reps: '10-15', notes: 'Focus on depth and control' },
        { name: 'DB RDL (glute focus)', sets: 3, reps: '10-15', notes: 'Bend knees more to target glutes' },
        { name: 'Hip Abduction', sets: 3, reps: '10-20', notes: 'Upper glute shelf work' },
      ]
    },
    {
      id: 'zone2-2',
      name: 'Zone 2 + Stretch',
      type: 'cardio-z2',
      duration: '50 min + 15 min',
      icon: '🚶',
      color: '#B7D5E8',
      description: 'Easy cardio followed by gentle stretching',
      options: ['Walk + yoga', 'Bike + foam roll', 'Swim + stretch']
    },
  ];

  const getWeeklyStats = () => {
    const now = Date.now();
    const weekAgo = now - 7 * 24 * 60 * 60 * 1000;
    
    let zone2Minutes = 0;
    let vigorousMinutes = 0;
    let strengthSessions = 0;
    let mobilitySessions = 0;

    Object.entries(completedSessions).forEach(([key, timestamp]: [string, number]) => {
      if (timestamp > weekAgo) {
        const session = sessions.find(s => s.id === key.split('-').slice(0, -1).join('-'));
        if (session) {
          if (session.type === 'cardio-z2') zone2Minutes += 50;
          if (session.type === 'cardio-vig') vigorousMinutes += 25;
          if (session.type === 'strength') strengthSessions++;
          if (session.type === 'mobility') mobilitySessions++;
        }
      }
    });

    return { zone2Minutes, vigorousMinutes, strengthSessions, mobilitySessions };
  };

  const toggleSession = (sessionId: string) => {
    const key = `${sessionId}-${Date.now()}`;
    setCompletedSessions(prev => ({
      ...prev,
      [key]: Date.now()
    }));
  };

  const stats = getWeeklyStats();

  // Info Modal Component
  const InfoModal = ({ exercise, onClose }: { exercise: string; onClose: () => void }) => {
    const info = exerciseDatabase[exercise];
    if (!info) return null;

    return (
      <div 
        style={{
          position: 'fixed',
          inset: 0,
          background: 'rgba(0,0,0,0.85)',
          zIndex: 1000,
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
          padding: '20px',
          overflow: 'auto',
        }}
        onClick={onClose}
      >
        <div 
          style={{
            background: '#2a2a2a',
            borderRadius: '20px',
            maxWidth: '600px',
            width: '100%',
            maxHeight: '90vh',
            overflow: 'auto',
            position: 'relative',
          }}
          onClick={e => e.stopPropagation()}
        >
          {/* Header Image */}
          <div style={{ position: 'relative' }}>
            <img 
              src={info.image} 
              alt={exercise}
              style={{
                width: '100%',
                height: '200px',
                objectFit: 'cover',
                borderRadius: '20px 20px 0 0',
              }}
            />
            <button 
              onClick={onClose}
              style={{
                position: 'absolute',
                top: '16px',
                right: '16px',
                width: '36px',
                height: '36px',
                borderRadius: '50%',
                background: 'rgba(0,0,0,0.5)',
                border: 'none',
                color: 'white',
                fontSize: '20px',
                cursor: 'pointer',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
              }}
            >
              ✕
            </button>
          </div>

          <div style={{ padding: '24px' }}>
            <h2 style={{
              fontFamily: '"Fraunces", serif',
              fontSize: '1.8rem',
              fontWeight: 600,
              margin: '0 0 8px 0',
              color: '#f5f5f0',
            }}>
              {exercise}
            </h2>
            <p style={{
              color: 'rgba(245,245,240,0.5)',
              fontSize: '0.9rem',
              margin: '0 0 24px 0',
            }}>
              {info.muscles}
            </p>

            {/* Setup */}
            <div style={{ marginBottom: '20px' }}>
              <h3 style={{
                color: '#B7D5E8',
                fontSize: '0.85rem',
                fontWeight: 600,
                textTransform: 'uppercase',
                letterSpacing: '0.05em',
                marginBottom: '12px',
              }}>
                Setup
              </h3>
              {info.setup.map((step: string, i: number) => (
                <div key={i} style={{
                  display: 'flex',
                  gap: '12px',
                  marginBottom: '8px',
                  color: 'rgba(245,245,240,0.8)',
                  fontSize: '0.95rem',
                  lineHeight: 1.5,
                }}>
                  <span style={{ color: '#B7D5E8', fontWeight: 600 }}>{i + 1}.</span>
                  <span>{step}</span>
                </div>
              ))}
            </div>

            {/* Execution */}
            <div style={{ marginBottom: '20px' }}>
              <h3 style={{
                color: '#D5E8B7',
                fontSize: '0.85rem',
                fontWeight: 600,
                textTransform: 'uppercase',
                letterSpacing: '0.05em',
                marginBottom: '12px',
              }}>
                Execution
              </h3>
              {info.execution.map((step: string, i: number) => (
                <div key={i} style={{
                  display: 'flex',
                  gap: '12px',
                  marginBottom: '8px',
                  color: 'rgba(245,245,240,0.8)',
                  fontSize: '0.95rem',
                  lineHeight: 1.5,
                }}>
                  <span style={{ color: '#D5E8B7', fontWeight: 600 }}>{i + 1}.</span>
                  <span>{step}</span>
                </div>
              ))}
            </div>

            {/* Key Cues */}
            <div style={{ marginBottom: '20px' }}>
              <h3 style={{
                color: '#E8D5B7',
                fontSize: '0.85rem',
                fontWeight: 600,
                textTransform: 'uppercase',
                letterSpacing: '0.05em',
                marginBottom: '12px',
              }}>
                Key Cues
              </h3>
              <div style={{ display: 'flex', flexWrap: 'wrap', gap: '8px' }}>
                {info.cues.map((cue: string, i: number) => (
                  <span key={i} style={{
                    background: 'rgba(232,213,183,0.15)',
                    border: '1px solid rgba(232,213,183,0.3)',
                    padding: '8px 14px',
                    borderRadius: '20px',
                    fontSize: '0.85rem',
                    color: '#E8D5B7',
                  }}>
                    {cue}
                  </span>
                ))}
              </div>
            </div>

            {/* Progression note if exists */}
            {info.progression && (
              <div style={{
                background: 'rgba(183,213,232,0.1)',
                border: '1px solid rgba(183,213,232,0.2)',
                borderRadius: '12px',
                padding: '16px',
                marginBottom: '20px',
              }}>
                <p style={{
                  color: 'rgba(245,245,240,0.8)',
                  fontSize: '0.9rem',
                  margin: 0,
                  lineHeight: 1.5,
                }}>
                  💡 <strong>Tip:</strong> {info.progression}
                </p>
              </div>
            )}

            {/* Video link */}
            {info.video && (
              <a 
                href={info.video}
                target="_blank"
                rel="noopener noreferrer"
                style={{
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'center',
                  gap: '8px',
                  background: 'rgba(255,0,0,0.1)',
                  border: '1px solid rgba(255,0,0,0.3)',
                  padding: '14px',
                  borderRadius: '12px',
                  color: '#ff6b6b',
                  textDecoration: 'none',
                  fontSize: '0.95rem',
                  fontWeight: 500,
                }}
              >
                ▶ Watch Video Tutorial
              </a>
            )}
          </div>
        </div>
      </div>
    );
  };

  return (
    <div style={{
      minHeight: '100vh',
      background: 'linear-gradient(135deg, #1a1a1a 0%, #2d2d2d 100%)',
      fontFamily: '"Instrument Sans", system-ui, sans-serif',
      color: '#f5f5f0',
      padding: '24px',
    }}>
      <style>{`
        @import url('https://fonts.googleapis.com/css2?family=Instrument+Sans:wght@400;500;600;700&family=Fraunces:opsz,wght@9..144,400;9..144,600&display=swap');
        
        * { box-sizing: border-box; }
        
        .session-card {
          transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
          cursor: pointer;
        }
        .session-card:hover {
          transform: translateY(-2px);
          box-shadow: 0 8px 30px rgba(0,0,0,0.3);
        }
        
        .progress-ring {
          transition: stroke-dashoffset 0.5s ease;
        }
        
        .complete-btn, .info-btn {
          transition: all 0.2s ease;
        }
        .complete-btn:hover, .info-btn:hover {
          transform: scale(1.02);
        }
        .complete-btn:active, .info-btn:active {
          transform: scale(0.98);
        }
        
        input[type="text"], input[type="number"] {
          background: rgba(255,255,255,0.1);
          border: 1px solid rgba(255,255,255,0.2);
          border-radius: 6px;
          padding: 8px 12px;
          color: #f5f5f0;
          font-size: 14px;
          width: 100%;
        }
        input:focus {
          outline: none;
          border-color: rgba(255,255,255,0.4);
        }
      `}</style>

      {/* Info Modal */}
      {infoModal && (
        <InfoModal 
          exercise={infoModal} 
          onClose={() => setInfoModal(null)} 
        />
      )}

      {/* Header */}
      <header style={{ marginBottom: '32px' }}>
        <h1 style={{
          fontFamily: '"Fraunces", serif',
          fontSize: '2.5rem',
          fontWeight: 600,
          margin: 0,
          letterSpacing: '-0.02em',
        }}>
          Beginner Program
        </h1>
        <p style={{
          color: 'rgba(245,245,240,0.6)',
          marginTop: '8px',
          fontSize: '1rem',
        }}>
          8-session cycle • Split for sustainable progress
        </p>
      </header>

      {/* Weekly Progress */}
      <section style={{
        display: 'grid',
        gridTemplateColumns: 'repeat(auto-fit, minmax(140px, 1fr))',
        gap: '16px',
        marginBottom: '40px',
      }}>
        {/* Zone 2 Progress */}
        <div style={{
          background: 'rgba(183, 213, 232, 0.1)',
          borderRadius: '16px',
          padding: '20px',
          textAlign: 'center',
        }}>
          <svg width="80" height="80" viewBox="0 0 80 80" style={{ margin: '0 auto 12px' }}>
            <circle cx="40" cy="40" r="35" fill="none" stroke="rgba(255,255,255,0.1)" strokeWidth="6"/>
            <circle 
              cx="40" cy="40" r="35" 
              fill="none" 
              stroke="#B7D5E8" 
              strokeWidth="6"
              strokeLinecap="round"
              strokeDasharray={`${2 * Math.PI * 35}`}
              strokeDashoffset={`${2 * Math.PI * 35 * (1 - Math.min(stats.zone2Minutes / 150, 1))}`}
              transform="rotate(-90 40 40)"
              className="progress-ring"
            />
            <text x="40" y="44" textAnchor="middle" fill="#f5f5f0" fontSize="16" fontWeight="600">
              {stats.zone2Minutes}
            </text>
          </svg>
          <div style={{ fontSize: '0.85rem', color: 'rgba(245,245,240,0.7)' }}>Zone 2</div>
          <div style={{ fontSize: '0.75rem', color: 'rgba(245,245,240,0.5)' }}>/ 150 min</div>
        </div>

        {/* Vigorous Progress */}
        <div style={{
          background: 'rgba(232, 196, 183, 0.1)',
          borderRadius: '16px',
          padding: '20px',
          textAlign: 'center',
        }}>
          <svg width="80" height="80" viewBox="0 0 80 80" style={{ margin: '0 auto 12px' }}>
            <circle cx="40" cy="40" r="35" fill="none" stroke="rgba(255,255,255,0.1)" strokeWidth="6"/>
            <circle 
              cx="40" cy="40" r="35" 
              fill="none" 
              stroke="#E8C4B7" 
              strokeWidth="6"
              strokeLinecap="round"
              strokeDasharray={`${2 * Math.PI * 35}`}
              strokeDashoffset={`${2 * Math.PI * 35 * (1 - Math.min(stats.vigorousMinutes / 75, 1))}`}
              transform="rotate(-90 40 40)"
              className="progress-ring"
            />
            <text x="40" y="44" textAnchor="middle" fill="#f5f5f0" fontSize="16" fontWeight="600">
              {stats.vigorousMinutes}
            </text>
          </svg>
          <div style={{ fontSize: '0.85rem', color: 'rgba(245,245,240,0.7)' }}>Vigorous</div>
          <div style={{ fontSize: '0.75rem', color: 'rgba(245,245,240,0.5)' }}>/ 75 min</div>
        </div>

        {/* Strength Sessions */}
        <div style={{
          background: 'rgba(232, 213, 183, 0.1)',
          borderRadius: '16px',
          padding: '20px',
          textAlign: 'center',
        }}>
          <div style={{ 
            fontSize: '2.5rem', 
            fontWeight: 700, 
            color: '#E8D5B7',
            lineHeight: 1,
            marginBottom: '8px',
            marginTop: '16px'
          }}>
            {stats.strengthSessions}
          </div>
          <div style={{ fontSize: '0.85rem', color: 'rgba(245,245,240,0.7)' }}>Strength</div>
          <div style={{ fontSize: '0.75rem', color: 'rgba(245,245,240,0.5)' }}>sessions</div>
        </div>

        {/* Mobility */}
        <div style={{
          background: 'rgba(232, 183, 213, 0.1)',
          borderRadius: '16px',
          padding: '20px',
          textAlign: 'center',
        }}>
          <div style={{ 
            fontSize: '2.5rem', 
            fontWeight: 700, 
            color: '#E8B7D5',
            lineHeight: 1,
            marginBottom: '8px',
            marginTop: '16px'
          }}>
            {stats.mobilitySessions}
          </div>
          <div style={{ fontSize: '0.85rem', color: 'rgba(245,245,240,0.7)' }}>Mobility</div>
          <div style={{ fontSize: '0.75rem', color: 'rgba(245,245,240,0.5)' }}>sessions</div>
        </div>
      </section>

      {/* Sessions */}
      <section>
        <h2 style={{
          fontFamily: '"Fraunces", serif',
          fontSize: '1.5rem',
          fontWeight: 500,
          marginBottom: '20px',
          color: 'rgba(245,245,240,0.9)',
        }}>
          Your Sessions
        </h2>
        
        <div style={{ display: 'flex', flexDirection: 'column', gap: '12px' }}>
          {sessions.map((session, idx) => (
            <div 
              key={session.id}
              className="session-card"
              style={{
                background: `linear-gradient(135deg, ${session.color}15 0%, ${session.color}08 100%)`,
                borderRadius: '16px',
                border: `1px solid ${session.color}30`,
                overflow: 'hidden',
              }}
            >
              {/* Session Header */}
              <div 
                onClick={() => setExpandedSession(expandedSession === session.id ? null : session.id)}
                style={{
                  padding: '20px',
                  display: 'flex',
                  alignItems: 'center',
                  gap: '16px',
                }}
              >
                <div style={{
                  width: '28px',
                  height: '28px',
                  borderRadius: '50%',
                  background: `${session.color}30`,
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'center',
                  fontSize: '0.8rem',
                  fontWeight: 600,
                  color: session.color,
                }}>
                  {idx + 1}
                </div>
                
                <span style={{ fontSize: '1.5rem' }}>{session.icon}</span>
                
                <div style={{ flex: 1 }}>
                  <div style={{ 
                    fontWeight: 600, 
                    fontSize: '1.1rem',
                    marginBottom: '2px',
                  }}>
                    {session.name}
                  </div>
                  <div style={{ 
                    fontSize: '0.85rem', 
                    color: 'rgba(245,245,240,0.5)',
                  }}>
                    {session.duration}
                  </div>
                </div>

                <div style={{
                  width: '32px',
                  height: '32px',
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'center',
                  color: 'rgba(245,245,240,0.4)',
                  transform: expandedSession === session.id ? 'rotate(180deg)' : 'rotate(0)',
                  transition: 'transform 0.2s ease',
                }}>
                  ▼
                </div>
              </div>

              {/* Expanded Content */}
              {expandedSession === session.id && (
                <div style={{
                  padding: '0 20px 20px',
                  borderTop: `1px solid ${session.color}20`,
                }}>
                  {session.exercises && (
                    <div style={{ marginTop: '16px' }}>
                      {session.exercises.map((ex, i) => (
                        <div 
                          key={i}
                          style={{
                            padding: '16px',
                            background: 'rgba(0,0,0,0.2)',
                            borderRadius: '12px',
                            marginBottom: '12px',
                          }}
                        >
                          <div style={{ 
                            display: 'flex', 
                            justifyContent: 'space-between',
                            alignItems: 'flex-start',
                            marginBottom: '8px',
                          }}>
                            <div style={{ display: 'flex', alignItems: 'center', gap: '10px' }}>
                              <div style={{ fontWeight: 600 }}>{ex.name}</div>
                              {exerciseDatabase[ex.name] && (
                                <button
                                  className="info-btn"
                                  onClick={(e) => {
                                    e.stopPropagation();
                                    setInfoModal(ex.name);
                                  }}
                                  style={{
                                    width: '24px',
                                    height: '24px',
                                    borderRadius: '50%',
                                    background: 'rgba(183,213,232,0.2)',
                                    border: '1px solid rgba(183,213,232,0.4)',
                                    color: '#B7D5E8',
                                    fontSize: '0.75rem',
                                    fontWeight: 700,
                                    cursor: 'pointer',
                                    display: 'flex',
                                    alignItems: 'center',
                                    justifyContent: 'center',
                                  }}
                                >
                                  ?
                                </button>
                              )}
                            </div>
                            <div style={{ 
                              fontSize: '0.85rem',
                              color: session.color,
                              fontWeight: 500,
                            }}>
                              {ex.sets} × {ex.reps}
                            </div>
                          </div>
                          <div style={{ 
                            fontSize: '0.85rem', 
                            color: 'rgba(245,245,240,0.5)',
                            marginBottom: '12px',
                          }}>
                            {ex.notes}
                          </div>
                          <div style={{ display: 'flex', gap: '12px' }}>
                            <div style={{ flex: 1 }}>
                              <label style={{ 
                                fontSize: '0.75rem', 
                                color: 'rgba(245,245,240,0.4)',
                                display: 'block',
                                marginBottom: '4px',
                              }}>
                                Weight
                              </label>
                              <input 
                                type="text" 
                                placeholder="e.g., 10kg"
                                value={weights[`${session.id}-${i}`] || ''}
                                onChange={(e) => setWeights(prev => ({
                                  ...prev,
                                  [`${session.id}-${i}`]: e.target.value
                                }))}
                              />
                            </div>
                            <div style={{ flex: 1 }}>
                              <label style={{ 
                                fontSize: '0.75rem', 
                                color: 'rgba(245,245,240,0.4)',
                                display: 'block',
                                marginBottom: '4px',
                              }}>
                                Notes
                              </label>
                              <input 
                                type="text" 
                                placeholder="How did it feel?"
                                value={exerciseNotes[`${session.id}-${i}`] || ''}
                                onChange={(e) => setExerciseNotes(prev => ({
                                  ...prev,
                                  [`${session.id}-${i}`]: e.target.value
                                }))}
                              />
                            </div>
                          </div>
                        </div>
                      ))}
                    </div>
                  )}

                  {session.description && (
                    <div style={{ 
                      marginTop: '16px',
                      padding: '16px',
                      background: 'rgba(0,0,0,0.2)',
                      borderRadius: '12px',
                    }}>
                      <div style={{ 
                        fontSize: '0.9rem', 
                        color: 'rgba(245,245,240,0.7)',
                        marginBottom: '12px',
                      }}>
                        {session.description}
                      </div>
                      {session.options && (
                        <div style={{ 
                          display: 'flex', 
                          flexWrap: 'wrap', 
                          gap: '8px',
                        }}>
                          {session.options.map((opt, i) => (
                            <span 
                              key={i}
                              style={{
                                padding: '6px 12px',
                                background: `${session.color}20`,
                                borderRadius: '20px',
                                fontSize: '0.85rem',
                                color: session.color,
                              }}
                            >
                              {opt}
                            </span>
                          ))}
                        </div>
                      )}
                      {session.movements && (
                        <div style={{ 
                          display: 'flex', 
                          flexWrap: 'wrap', 
                          gap: '8px',
                        }}>
                          {session.movements.map((mov, i) => (
                            <span 
                              key={i}
                              style={{
                                padding: '6px 12px',
                                background: `${session.color}20`,
                                borderRadius: '20px',
                                fontSize: '0.85rem',
                                color: session.color,
                              }}
                            >
                              {mov}
                            </span>
                          ))}
                        </div>
                      )}
                    </div>
                  )}

                  <button
                    className="complete-btn"
                    onClick={() => toggleSession(session.id)}
                    style={{
                      width: '100%',
                      marginTop: '16px',
                      padding: '14px',
                      background: session.color,
                      color: '#1a1a1a',
                      border: 'none',
                      borderRadius: '12px',
                      fontWeight: 600,
                      fontSize: '1rem',
                      cursor: 'pointer',
                    }}
                  >
                    ✓ Complete Session
                  </button>
                </div>
              )}
            </div>
          ))}
        </div>
      </section>

      {/* Philosophy Note */}
      <section style={{
        marginTop: '40px',
        padding: '24px',
        background: 'rgba(255,255,255,0.03)',
        borderRadius: '16px',
        border: '1px solid rgba(255,255,255,0.08)',
      }}>
        <h3 style={{
          fontFamily: '"Fraunces", serif',
          fontSize: '1.1rem',
          fontWeight: 500,
          marginBottom: '12px',
          color: 'rgba(245,245,240,0.8)',
        }}>
          How to use this
        </h3>
        <ul style={{
          margin: 0,
          padding: '0 0 0 20px',
          color: 'rgba(245,245,240,0.6)',
          fontSize: '0.9rem',
          lineHeight: 1.7,
        }}>
          <li>Work through sessions in order, but skip ahead if life happens</li>
          <li>Rest at least 1 day between strength sessions</li>
          <li>Tap the <strong style={{color: '#B7D5E8'}}>?</strong> button on any exercise for form tips</li>
          <li>Cardio can go anywhere — listen to your body</li>
          <li>The weekly targets are guides, not rules</li>
          <li>Track weights to see yourself getting stronger over time</li>
        </ul>
      </section>
    </div>
  );
};

export default WorkoutTracker;