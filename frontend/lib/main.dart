import 'package:flutter/material.dart';
import 'package:http/http.dart' as http;
import 'dart:convert';

void main() {
  runApp(const PokerApp());
}

class PokerApp extends StatelessWidget {
  const PokerApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'Texas Hold\'em Poker Evaluator',
      theme: ThemeData(
        primarySwatch: Colors.green,
        useMaterial3: true,
      ),
      home: const PokerHomePage(),
    );
  }
}

class PokerHomePage extends StatefulWidget {
  const PokerHomePage({super.key});

  @override
  State<PokerHomePage> createState() => _PokerHomePageState();
}

class _PokerHomePageState extends State<PokerHomePage> {
  final String apiBaseUrl = ''; // Relative URLs; nginx proxies /api to backend
  int _selectedIndex = 0;

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('Texas Hold\'em Poker Evaluator'),
        backgroundColor: Colors.green[700],
      ),
      body: IndexedStack(
        index: _selectedIndex,
        children: [
          EvaluateHandTab(apiBaseUrl: apiBaseUrl),
          CompareHandsTab(apiBaseUrl: apiBaseUrl),
          WinProbabilityTab(apiBaseUrl: apiBaseUrl),
        ],
      ),
      bottomNavigationBar: BottomNavigationBar(
        currentIndex: _selectedIndex,
        onTap: (index) {
          setState(() {
            _selectedIndex = index;
          });
        },
        items: const [
          BottomNavigationBarItem(
            icon: Icon(Icons.assessment),
            label: 'Evaluate Hand',
          ),
          BottomNavigationBarItem(
            icon: Icon(Icons.compare_arrows),
            label: 'Compare Hands',
          ),
          BottomNavigationBarItem(
            icon: Icon(Icons.casino),
            label: 'Win Probability',
          ),
        ],
      ),
    );
  }
}

class EvaluateHandTab extends StatefulWidget {
  final String apiBaseUrl;

  const EvaluateHandTab({super.key, required this.apiBaseUrl});

  @override
  State<EvaluateHandTab> createState() => _EvaluateHandTabState();
}

class _EvaluateHandTabState extends State<EvaluateHandTab> {
  final TextEditingController _holeCard1Controller = TextEditingController();
  final TextEditingController _holeCard2Controller = TextEditingController();
  final List<TextEditingController> _communityCardControllers = List.generate(
    5,
    (index) => TextEditingController(),
  );
  Map<String, dynamic>? _result;
  String? _error;

  Future<void> _evaluateHand() async {
    setState(() {
      _result = null;
      _error = null;
    });

    final holeCards = [
      _holeCard1Controller.text.trim().toUpperCase(),
      _holeCard2Controller.text.trim().toUpperCase(),
    ];

    final communityCards = _communityCardControllers
        .map((c) => c.text.trim().toUpperCase())
        .where((s) => s.isNotEmpty)
        .toList();

    try {
      final apiUrl = widget.apiBaseUrl.startsWith('http') 
          ? '${widget.apiBaseUrl}/api/evaluate'
          : '/api/evaluate';
      final response = await http.post(
        Uri.parse(apiUrl),
        headers: {'Content-Type': 'application/json'},
        body: jsonEncode({
          'holeCards': holeCards,
          'communityCards': communityCards,
        }),
      );

      if (response.statusCode == 200) {
        setState(() {
          _result = jsonDecode(response.body);
        });
      } else {
        final errorData = jsonDecode(response.body);
        setState(() {
          _error = errorData['error'] ?? 'Unknown error';
        });
      }
    } catch (e) {
      setState(() {
        _error = 'Error: $e';
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.all(16.0),
      child: SingleChildScrollView(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            const Text(
              'Evaluate Best Hand',
              style: TextStyle(fontSize: 24, fontWeight: FontWeight.bold),
            ),
            const SizedBox(height: 16),
            const Text('Hole Cards (2 cards):'),
            Row(
              children: [
                Expanded(
                  child: TextField(
                    controller: _holeCard1Controller,
                    decoration: const InputDecoration(
                      labelText: 'Card 1 (e.g., HA)',
                      border: OutlineInputBorder(),
                    ),
                  ),
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: TextField(
                    controller: _holeCard2Controller,
                    decoration: const InputDecoration(
                      labelText: 'Card 2 (e.g., S7)',
                      border: OutlineInputBorder(),
                    ),
                  ),
                ),
              ],
            ),
            const SizedBox(height: 16),
            const Text('Community Cards (0-5 cards):'),
            ...List.generate(5, (index) {
              return Padding(
                padding: const EdgeInsets.only(bottom: 8.0),
                child: TextField(
                  controller: _communityCardControllers[index],
                  decoration: InputDecoration(
                    labelText: 'Community Card ${index + 1} (e.g., CT)',
                    border: const OutlineInputBorder(),
                  ),
                ),
              );
            }),
            const SizedBox(height: 16),
            ElevatedButton(
              onPressed: _evaluateHand,
              style: ElevatedButton.styleFrom(
                backgroundColor: Colors.green[700],
                padding: const EdgeInsets.symmetric(vertical: 16),
              ),
              child: const Text('Evaluate Hand', style: TextStyle(fontSize: 16)),
            ),
            if (_error != null)
              Padding(
                padding: const EdgeInsets.only(top: 16.0),
                child: Text(
                  _error!,
                  style: const TextStyle(color: Colors.red, fontSize: 16),
                ),
              ),
            if (_result != null)
              Padding(
                padding: const EdgeInsets.only(top: 16.0),
                child: Card(
                  child: Padding(
                    padding: const EdgeInsets.all(16.0),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          'Hand Type: ${_result!['handType']}',
                          style: const TextStyle(
                            fontSize: 20,
                            fontWeight: FontWeight.bold,
                          ),
                        ),
                        const SizedBox(height: 8),
                        Text('Cards: ${(_result!['cards'] as List).join(', ')}'),
                        const SizedBox(height: 8),
                        Text('Value: ${_result!['value']}'),
                      ],
                    ),
                  ),
                ),
              ),
          ],
        ),
      ),
    );
  }
}

class CompareHandsTab extends StatefulWidget {
  final String apiBaseUrl;

  const CompareHandsTab({super.key, required this.apiBaseUrl});

  @override
  State<CompareHandsTab> createState() => _CompareHandsTabState();
}

class _CompareHandsTabState extends State<CompareHandsTab> {
  final TextEditingController _player1Card1Controller = TextEditingController();
  final TextEditingController _player1Card2Controller = TextEditingController();
  final TextEditingController _player2Card1Controller = TextEditingController();
  final TextEditingController _player2Card2Controller = TextEditingController();
  final List<TextEditingController> _communityCardControllers = List.generate(
    5,
    (index) => TextEditingController(),
  );
  Map<String, dynamic>? _result;
  String? _error;

  Future<void> _compareHands() async {
    setState(() {
      _result = null;
      _error = null;
    });

    final player1HoleCards = [
      _player1Card1Controller.text.trim().toUpperCase(),
      _player1Card2Controller.text.trim().toUpperCase(),
    ];

    final player2HoleCards = [
      _player2Card1Controller.text.trim().toUpperCase(),
      _player2Card2Controller.text.trim().toUpperCase(),
    ];

    final communityCards = _communityCardControllers
        .map((c) => c.text.trim().toUpperCase())
        .where((s) => s.isNotEmpty)
        .toList();

    try {
      final apiUrl = widget.apiBaseUrl.startsWith('http')
          ? '${widget.apiBaseUrl}/api/compare'
          : '/api/compare';
      final response = await http.post(
        Uri.parse(apiUrl),
        headers: {'Content-Type': 'application/json'},
        body: jsonEncode({
          'player1HoleCards': player1HoleCards,
          'player2HoleCards': player2HoleCards,
          'communityCards': communityCards,
        }),
      );

      if (response.statusCode == 200) {
        setState(() {
          _result = jsonDecode(response.body);
        });
      } else {
        final errorData = jsonDecode(response.body);
        setState(() {
          _error = errorData['error'] ?? 'Unknown error';
        });
      }
    } catch (e) {
      setState(() {
        _error = 'Error: $e';
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.all(16.0),
      child: SingleChildScrollView(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            const Text(
              'Compare Two Hands',
              style: TextStyle(fontSize: 24, fontWeight: FontWeight.bold),
            ),
            const SizedBox(height: 16),
            const Text('Player 1 Hole Cards:'),
            Row(
              children: [
                Expanded(
                  child: TextField(
                    controller: _player1Card1Controller,
                    decoration: const InputDecoration(
                      labelText: 'Card 1',
                      border: OutlineInputBorder(),
                    ),
                  ),
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: TextField(
                    controller: _player1Card2Controller,
                    decoration: const InputDecoration(
                      labelText: 'Card 2',
                      border: OutlineInputBorder(),
                    ),
                  ),
                ),
              ],
            ),
            const SizedBox(height: 16),
            const Text('Player 2 Hole Cards:'),
            Row(
              children: [
                Expanded(
                  child: TextField(
                    controller: _player2Card1Controller,
                    decoration: const InputDecoration(
                      labelText: 'Card 1',
                      border: OutlineInputBorder(),
                    ),
                  ),
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: TextField(
                    controller: _player2Card2Controller,
                    decoration: const InputDecoration(
                      labelText: 'Card 2',
                      border: OutlineInputBorder(),
                    ),
                  ),
                ),
              ],
            ),
            const SizedBox(height: 16),
            const Text('Community Cards (0-5 cards):'),
            ...List.generate(5, (index) {
              return Padding(
                padding: const EdgeInsets.only(bottom: 8.0),
                child: TextField(
                  controller: _communityCardControllers[index],
                  decoration: InputDecoration(
                    labelText: 'Community Card ${index + 1}',
                    border: const OutlineInputBorder(),
                  ),
                ),
              );
            }),
            const SizedBox(height: 16),
            ElevatedButton(
              onPressed: _compareHands,
              style: ElevatedButton.styleFrom(
                backgroundColor: Colors.green[700],
                padding: const EdgeInsets.symmetric(vertical: 16),
              ),
              child: const Text('Compare Hands', style: TextStyle(fontSize: 16)),
            ),
            if (_error != null)
              Padding(
                padding: const EdgeInsets.only(top: 16.0),
                child: Text(
                  _error!,
                  style: const TextStyle(color: Colors.red, fontSize: 16),
                ),
              ),
            if (_result != null)
              Padding(
                padding: const EdgeInsets.only(top: 16.0),
                child: Card(
                  child: Padding(
                    padding: const EdgeInsets.all(16.0),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          'Winner: ${_result!['winner']}',
                          style: TextStyle(
                            fontSize: 20,
                            fontWeight: FontWeight.bold,
                            color: _result!['winner'] == 'tie'
                                ? Colors.orange
                                : Colors.green[700],
                          ),
                        ),
                        const SizedBox(height: 16),
                        const Text(
                          'Player 1:',
                          style: TextStyle(fontWeight: FontWeight.bold),
                        ),
                        Text(
                          '  Hand: ${_result!['player1Hand']['handType']}',
                        ),
                        Text(
                          '  Cards: ${(_result!['player1Hand']['cards'] as List).join(', ')}',
                        ),
                        const SizedBox(height: 8),
                        const Text(
                          'Player 2:',
                          style: TextStyle(fontWeight: FontWeight.bold),
                        ),
                        Text(
                          '  Hand: ${_result!['player2Hand']['handType']}',
                        ),
                        Text(
                          '  Cards: ${(_result!['player2Hand']['cards'] as List).join(', ')}',
                        ),
                      ],
                    ),
                  ),
                ),
              ),
          ],
        ),
      ),
    );
  }
}

class WinProbabilityTab extends StatefulWidget {
  final String apiBaseUrl;

  const WinProbabilityTab({super.key, required this.apiBaseUrl});

  @override
  State<WinProbabilityTab> createState() => _WinProbabilityTabState();
}

class _WinProbabilityTabState extends State<WinProbabilityTab> {
  final TextEditingController _holeCard1Controller = TextEditingController();
  final TextEditingController _holeCard2Controller = TextEditingController();
  final List<TextEditingController> _communityCardControllers = List.generate(
    5,
    (index) => TextEditingController(),
  );
  final TextEditingController _numPlayersController =
      TextEditingController(text: '2');
  final TextEditingController _numSimulationsController =
      TextEditingController(text: '10000');
  double? _probability;
  String? _error;

  Future<void> _calculateProbability() async {
    setState(() {
      _probability = null;
      _error = null;
    });

    final holeCards = [
      _holeCard1Controller.text.trim().toUpperCase(),
      _holeCard2Controller.text.trim().toUpperCase(),
    ];

    final communityCards = _communityCardControllers
        .map((c) => c.text.trim().toUpperCase())
        .where((s) => s.isNotEmpty)
        .toList();

    final numPlayers = int.tryParse(_numPlayersController.text) ?? 2;
    final numSimulations =
        int.tryParse(_numSimulationsController.text) ?? 10000;

    try {
      final apiUrl = widget.apiBaseUrl.startsWith('http') 
          ? '${widget.apiBaseUrl}/api/win-probability'
          : '/api/win-probability';
      final response = await http.post(
        Uri.parse(apiUrl),
        headers: {'Content-Type': 'application/json'},
        body: jsonEncode({
          'holeCards': holeCards,
          'communityCards': communityCards,
          'numPlayers': numPlayers,
          'numSimulations': numSimulations,
        }),
      );

      if (response.statusCode == 200) {
        final data = jsonDecode(response.body);
        setState(() {
          _probability = (data['probability'] as num).toDouble();
        });
      } else {
        final errorData = jsonDecode(response.body);
        setState(() {
          _error = errorData['error'] ?? 'Unknown error';
        });
      }
    } catch (e) {
      setState(() {
        _error = 'Error: $e';
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.all(16.0),
      child: SingleChildScrollView(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            const Text(
              'Win Probability (Monte Carlo)',
              style: TextStyle(fontSize: 24, fontWeight: FontWeight.bold),
            ),
            const SizedBox(height: 16),
            const Text('Hole Cards (2 cards):'),
            Row(
              children: [
                Expanded(
                  child: TextField(
                    controller: _holeCard1Controller,
                    decoration: const InputDecoration(
                      labelText: 'Card 1 (e.g., HA)',
                      border: OutlineInputBorder(),
                    ),
                  ),
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: TextField(
                    controller: _holeCard2Controller,
                    decoration: const InputDecoration(
                      labelText: 'Card 2 (e.g., S7)',
                      border: OutlineInputBorder(),
                    ),
                  ),
                ),
              ],
            ),
            const SizedBox(height: 16),
            const Text('Community Cards (0-5 cards):'),
            ...List.generate(5, (index) {
              return Padding(
                padding: const EdgeInsets.only(bottom: 8.0),
                child: TextField(
                  controller: _communityCardControllers[index],
                  decoration: InputDecoration(
                    labelText: 'Community Card ${index + 1}',
                    border: const OutlineInputBorder(),
                  ),
                ),
              );
            }),
            const SizedBox(height: 16),
            Row(
              children: [
                Expanded(
                  child: TextField(
                    controller: _numPlayersController,
                    decoration: const InputDecoration(
                      labelText: 'Number of Players',
                      border: OutlineInputBorder(),
                    ),
                    keyboardType: TextInputType.number,
                  ),
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: TextField(
                    controller: _numSimulationsController,
                    decoration: const InputDecoration(
                      labelText: 'Simulations',
                      border: OutlineInputBorder(),
                    ),
                    keyboardType: TextInputType.number,
                  ),
                ),
              ],
            ),
            const SizedBox(height: 16),
            ElevatedButton(
              onPressed: _calculateProbability,
              style: ElevatedButton.styleFrom(
                backgroundColor: Colors.green[700],
                padding: const EdgeInsets.symmetric(vertical: 16),
              ),
              child: const Text('Calculate Probability', style: TextStyle(fontSize: 16)),
            ),
            if (_error != null)
              Padding(
                padding: const EdgeInsets.only(top: 16.0),
                child: Text(
                  _error!,
                  style: const TextStyle(color: Colors.red, fontSize: 16),
                ),
              ),
            if (_probability != null)
              Padding(
                padding: const EdgeInsets.only(top: 16.0),
                child: Card(
                  child: Padding(
                    padding: const EdgeInsets.all(16.0),
                    child: Column(
                      children: [
                        Text(
                          'Win Probability: ${(_probability! * 100).toStringAsFixed(2)}%',
                          style: const TextStyle(
                            fontSize: 24,
                            fontWeight: FontWeight.bold,
                          ),
                        ),
                        const SizedBox(height: 8),
                        LinearProgressIndicator(
                          value: _probability,
                          minHeight: 20,
                          backgroundColor: Colors.grey[300],
                          valueColor: AlwaysStoppedAnimation<Color>(
                            Colors.green[700]!,
                          ),
                        ),
                      ],
                    ),
                  ),
                ),
              ),
          ],
        ),
      ),
    );
  }
}
